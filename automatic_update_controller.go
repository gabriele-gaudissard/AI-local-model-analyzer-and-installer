package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

// The worker belongs to the interface process. Stop joins it before application
// shutdown releases storage; it never creates an updater service.
func startAutomaticUpdateWorker(root string) func() {
	if skipAutoUpdate() || bootstrapRoot != "" || portableTrialID() != "" || standardTrialHash() != "" {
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
	go func() { defer close(done); runAutomaticUpdateChecks(ctx, root, checkUpdate, prepareAutomaticUpdate) }()
	var once sync.Once
	return func() { once.Do(func() { cancel(); <-done }) }
}

func readAutomaticUpdateStatus(root string) (automaticUpdateCheckState, error) {
	s := automaticUpdateCheckState{Schema: 1, Phase: "idle"}
	b, e := readUpdatePolicyBytes(filepath.Join(root, "automatic-update-check.json"))
	if os.IsNotExist(e) {
		return s, nil
	}
	if e != nil {
		return s, e
	}
	if json.Unmarshal(b, &s) != nil || s.Schema != 1 {
		return s, fmt.Errorf("Invalid automatic update status")
	}
	return s, nil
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
