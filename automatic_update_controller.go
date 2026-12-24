package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// The worker belongs to the interface process. Stop joins it before application
// shutdown releases storage; it never creates an updater service.
func startAutomaticUpdateWorker(root string) func() {
	trial := portableTrialID() != "" || standardTrialHash() != ""
	// --skip-update is an internal startup-activation bypass used by legacy and
	// native relaunches. Saved policy controls periodic checks in the live session.
	if bootstrapRoot != "" || os.Getenv("GITHUB_ACTIONS") == "true" || !trial && contains(os.Args, "--no-browser") {
		return func() {}
	}
	if isPortable() {
		if verifyPortablePresence() != nil {
			return func() {}
		}
	} else if os.MkdirAll(root, 0700) != nil {
		return func() {}
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		if trial {
			// The health trial becomes the live interface. Internal --skip-update
			// must not disable its periodic checks for the rest of that session.
			tick := time.NewTicker(100 * time.Millisecond)
			defer tick.Stop()
			for {
				committed := false
				if id := portableTrialID(); id != "" {
					s, e := readPortableUpdate(id)
					committed = e == nil && s.Phase == "committed"
					if committed {
						_, activeError := os.Lstat(filepath.Join(portableRoot, "updates", "active.json"))
						committed = os.IsNotExist(activeError)
					}
				} else {
					s, e := readStandardUpdate(standardTrialHash())
					committed = e == nil && s.Phase == "committed"
					if committed {
						_, activeError := os.Lstat(standardUpdateActive())
						committed = os.IsNotExist(activeError)
					}
				}
				if committed {
					break
				}
				select {
				case <-ctx.Done():
					return
				case <-tick.C:
				}
			}
		}
		runAutomaticUpdateChecks(ctx, root, checkUpdate, prepareAutomaticUpdate)
	}()
	var once sync.Once
	return func() { once.Do(func() { cancel(); <-done }) }
}

func readAutomaticUpdateStatus(root string) (automaticUpdateCheckState, error) {
	s := automaticUpdateCheckState{Schema: 1, Phase: "idle"}
	b, e := readUpdatePolicyBytes(automaticUpdateStatusPath(root))
	if os.IsNotExist(e) {
		return preparedUpdateStatus(root, s), nil
	}
	if e != nil {
		return s, e
	}
	if json.Unmarshal(b, &s) != nil || s.Schema != 1 {
		return s, fmt.Errorf("Invalid automatic update status")
	}
	return preparedUpdateStatus(root, s), nil
}

func preparedUpdateStatus(root string, s automaticUpdateCheckState) automaticUpdateCheckState {
	b, e := readUpdatePolicyBytes(automaticUpdateIndexPath(root))
	if e != nil || !hashPattern.MatchString(string(b)) {
		return s
	}
	b, e = readUpdatePolicyBytes(filepath.Join(automaticUpdatePlatformDir(root), string(b), "state.json"))
	if e != nil {
		return s
	}
	var p preparedAutomaticUpdate
	if json.Unmarshal(b, &p) == nil && p.Schema == 1 && p.Phase == "prepared" && newer(p.Version, appVersion) {
		s.Phase = "prepared-restart-required"
		s.AvailableVersion = p.Version
	}
	return s
}

func registerAutomaticUpdates(mux *http.ServeMux, s *session, root string) {
	mux.HandleFunc("/api/update/settings", func(w http.ResponseWriter, r *http.Request) {
		var a struct{ Policy *automaticUpdatePolicy }
		if r.ContentLength != 0 {
			if e := decode(w, r, &a); e != nil {
				problem(w, e)
				return
			}
		}
		if a.Policy != nil {
			// Idle activation is not yet available; don't accept an unsupported promise.
			if a.Policy.Apply != "restart" {
				problem(w, fmt.Errorf("Update application requires restart"))
				return
			}
			_, done, ok := s.acquire()
			if !ok {
				problem(w, fmt.Errorf("Another operation is running."))
				return
			}
			defer done()
			if e := saveAutomaticUpdatePolicy(root, *a.Policy); e != nil {
				problem(w, e)
				return
			}
		}
		p, e := readAutomaticUpdatePolicy(root)
		if e != nil {
			problem(w, e)
			return
		}
		state, e := readAutomaticUpdateStatus(root)
		if e != nil {
			problem(w, e)
			return
		}
		// Keep raw diagnostics separate from the translated user-facing phase.
		technical := state.Error
		state.Error = ""
		jsonOut(w, map[string]any{"Policy": p, "State": state, "InstalledVersion": appVersion, "Technical": technical})
	})
}
