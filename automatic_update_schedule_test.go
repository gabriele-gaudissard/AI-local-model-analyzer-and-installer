package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestAutomaticUpdateChecksAreInstallationScoped(t *testing.T) {
	root := t.TempDir()
	var calls atomic.Int32
	var wg sync.WaitGroup
	now := time.Now()
	probe := func(context.Context) (*updateInfo, error) { calls.Add(1); return nil, nil }
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _ = automaticUpdateCheckOnce(context.Background(), root, now, probe, nil) }()
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatal("duplicate checks", calls.Load())
	}
	if e := automaticUpdateCheckOnce(context.Background(), root, now.Add(5*time.Hour), probe, nil); e != nil {
		t.Fatal(e)
	}
	if calls.Load() != 2 {
		t.Fatal("periodic check missing")
	}
}
func TestAutomaticUpdateCheckCancellationStopsWorker(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	started, done := make(chan struct{}), make(chan struct{})
	probe := func(ctx context.Context) (*updateInfo, error) { close(started); <-ctx.Done(); return nil, ctx.Err() }
	go func() { runAutomaticUpdateChecks(ctx, t.TempDir(), probe, nil); close(done) }()
	<-started
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker remained after application cancellation")
	}
}
func TestAutomaticUpdatePreparationIsNotReportedInstalled(t *testing.T) {
	root := t.TempDir()
	probe := func(context.Context) (*updateInfo, error) { return &updateInfo{Version: "99.0.0"}, nil }
	prepare := func(context.Context, string, *updateInfo) (preparedAutomaticUpdate, error) {
		return preparedAutomaticUpdate{Phase: "prepared"}, nil
	}
	if e := automaticUpdateCheckOnce(context.Background(), root, time.Now(), probe, prepare); e != nil {
		t.Fatal(e)
	}
	b, _ := os.ReadFile(automaticUpdateStatusPath(root))
	var state automaticUpdateCheckState
	json.Unmarshal(b, &state)
	if state.Phase != "prepared-restart-required" {
		t.Fatal(state)
	}
}

func TestAutomaticUpdateOfflineAndUnavailableMarkerDoNotClaimInstallation(t *testing.T) {
	for _, unavailable := range []bool{false, true} {
		t.Run(map[bool]string{false: "offline", true: "unavailable-portable-identity"}[unavailable], func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "installation")
			if e := os.Mkdir(root, 0700); e != nil {
				t.Fatal(e)
			}
			beforeRoot, beforeID := portableRoot, portableIdentity
			defer func() { portableRoot, portableIdentity = beforeRoot, beforeID }()
			if unavailable {
				portableRoot, portableIdentity = root, "1234567890abcdef1234567890abcdef"
				raw, _ := json.Marshal(portableManifest{1, portableIdentity})
				if e := os.WriteFile(filepath.Join(root, portableMarker), raw, 0600); e != nil {
					t.Fatal(e)
				}
			}
			sentinel := filepath.Join(root, "preferences.json")
			os.WriteFile(sentinel, []byte("preserved"), 0600)
			probe := func(context.Context) (*updateInfo, error) {
				if unavailable {
					if e := os.Remove(filepath.Join(root, portableMarker)); e != nil {
						t.Fatal(e)
					}
				}
				return nil, errors.New("offline fixture")
			}
			called := false
			e := automaticUpdateCheckOnce(context.Background(), root, time.Now(), probe, func(context.Context, string, *updateInfo) (preparedAutomaticUpdate, error) {
				called = true
				return preparedAutomaticUpdate{}, nil
			})
			if e == nil || called {
				t.Fatal("failed check was reported as prepared/installed", e, called)
			}
			if unavailable {
				if _, e := os.Stat(filepath.Join(root, portableMarker)); !os.IsNotExist(e) {
					t.Fatal("unavailable portable identity was recreated", e)
				}
			} else {
				state, e := readAutomaticUpdateStatus(root)
				if e != nil || state.Phase != "error" || state.NextAttempt <= state.LastAttempt {
					t.Fatal(state, e)
				}
			}
			b, e := os.ReadFile(sentinel)
			if e != nil || string(b) != "preserved" {
				t.Fatal("failed check modified existing data", e)
			}
		})
	}
}
