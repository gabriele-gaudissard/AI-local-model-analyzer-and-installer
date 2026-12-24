package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type automaticUpdateCheckState struct {
	Schema                         int
	LastAttempt, NextAttempt       int64
	Phase, AvailableVersion, Error string
}
type automaticUpdateProbe func(context.Context) (*updateInfo, error)
type automaticUpdatePrepare func(context.Context, string, *updateInfo) (preparedAutomaticUpdate, error)

// Shared storage lock and durable next-attempt time prevent Analyzer and Chat
// from independently checking/downloading the same update. No service is created.
func automaticUpdateCheckOnce(ctx context.Context, root string, now time.Time, probe automaticUpdateProbe, prepare automaticUpdatePrepare) error {
	if probe == nil {
		return fmt.Errorf("Automatic update probe is missing")
	}
	p, e := readAutomaticUpdatePolicy(root)
	if e != nil {
		return e
	}
	if !p.Enabled {
		return nil
	}
	st, e := os.Lstat(root)
	if e != nil {
		return e
	}
	if !st.IsDir() {
		return fmt.Errorf("Automatic update storage is unavailable")
	}
	q, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	gate, e := lockStorage(q, filepath.Join(root, "automatic-update-check.lock"))
	cancel()
	if e != nil {
		return e
	}
	defer gate.Close()
	path := filepath.Join(root, "automatic-update-check.json")
	state := automaticUpdateCheckState{Schema: 1}
	b, e := readUpdatePolicyBytes(path)
	if e == nil {
		if len(b) > 8192 || json.Unmarshal(b, &state) != nil || state.Schema != 1 {
			return fmt.Errorf("Preserve corrupt update scheduling state for recovery")
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	// A moved drive may encounter a different clock. Do not defer checks forever.
	if state.NextAttempt > now.Unix() && state.LastAttempt <= now.Add(5*time.Minute).Unix() && state.NextAttempt <= now.Add(24*time.Hour+5*time.Minute).Unix() {
		return nil
	}
	save := func() error {
		if _, e := os.Stat(root); e != nil {
			return e
		}
		if isPortable() {
			if e := verifyPortablePresence(); e != nil {
				return e
			}
		}
		raw, e := json.Marshal(state)
		if e != nil {
			return e
		}
		return atomicWrite(path, raw)
	}
	state.LastAttempt = now.Unix()
	state.NextAttempt = now.Add(time.Duration(p.IntervalMinutes) * time.Minute).Unix()
	state.Phase = "checking"
	state.Error = ""
	if e = save(); e != nil {
		return e
	}
	work, stop := context.WithTimeout(ctx, 10*time.Minute)
	defer stop()
	u, e := probe(work)
	if e != nil {
		state.Phase = "error"
		state.Error = e.Error()
		if x := save(); x != nil {
			return x
		}
		return e
	}
	state.AvailableVersion = ""
	if u == nil {
		state.Phase = "up-to-date"
		return save()
	}
	state.AvailableVersion = u.Version
	state.Phase = "available"
	// Reload so disabling automatic downloads during a check takes effect.
	p, e = readAutomaticUpdatePolicy(root)
	if e != nil {
		return e
	}
	if !p.Enabled || !p.Download {
		return save()
	}
	if prepare == nil {
		return fmt.Errorf("Automatic update preparation is unavailable")
	}
	state.Phase = "downloading"
	if e = save(); e != nil {
		return e
	}
	_, e = prepare(work, root, u)
	if e != nil {
		state.Phase = "error"
		state.Error = e.Error()
	} else {
		state.Phase = "prepared-restart-required"
	}
	if x := save(); x != nil {
		return x
	}
	return e
}
func runAutomaticUpdateChecks(ctx context.Context, root string, probe automaticUpdateProbe, prepare automaticUpdatePrepare) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		_ = automaticUpdateCheckOnce(ctx, root, time.Now(), probe, prepare)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
