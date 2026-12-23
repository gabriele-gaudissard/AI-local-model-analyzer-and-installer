package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type modelDeletionDetails struct {
	Name, Backend, Origin, Reason, Revision string
	Size                                    int64
	Loaded, External, Allowed               bool
}

func modelDeleteDetails(ctx context.Context, name string) (modelDeletionDetails, error) {
	info := modelDeletionDetails{Name: name, Backend: backendName(), Origin: "local", Allowed: true}
	if isPortable() {
		info.Origin = "usb"
	}
	if name == "" || len(name) > 512 {
		return info, fmt.Errorf("Model unavailable")
	}
	if backendName() == "llama.cpp" {
		m, e := findLlamaModel(name)
		if e != nil {
			raw, x := os.ReadFile(filepath.Join(appDir(), "model-deletions", digest([]byte(name))+".json"))
			if x != nil || json.Unmarshal(raw, &m) != nil || m.Name != name {
				return info, e
			}
		}
		info.Size = m.Size
		info.Revision = digest(mustJSON(m))
		info.Loaded = integratedStatus().Model == name
		return info, nil
	}
	rows, e := listEngine(ctx, "/api/tags")
	if e != nil {
		return info, e
	}
	found := false
	for _, model := range rows {
		if model.Name == name {
			info.Size = model.Size
			info.Revision = model.Digest
			found = true
		}
	}
	if !found {
		return info, fmt.Errorf("Model unavailable")
	}
	info.External = engineURL() == baseURL
	if info.External {
		info.Origin = "external"
	}
	loaded, e := listEngine(ctx, "/api/ps")
	if e != nil {
		return info, e
	}
	for _, model := range loaded {
		if model.Name == name {
			info.Loaded = true
		}
	}
	if info.External && info.Loaded {
		info.Allowed = false
		info.Reason = "A loaded external model must be managed by its service owner"
	}
	return info, nil
}
func registerModelDeletion(mux *http.ServeMux, s *session) {
	mux.HandleFunc("/api/model/delete-info", func(w http.ResponseWriter, r *http.Request) {
		var a struct{ Name string }
		if e := decode(w, r, &a); e != nil {
			problem(w, e)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		info, e := modelDeleteDetails(ctx, a.Name)
		if e != nil {
			problem(w, e)
			return
		}
		jsonOut(w, info)
	})
	mux.HandleFunc("/api/model/delete", func(w http.ResponseWriter, r *http.Request) {
		var a struct {
			Name, Confirm, Backend, Revision string
			CancelActive, AuthorizeExternal  bool
		}
		if e := decode(w, r, &a); e != nil || a.Name == "" || a.Name != a.Confirm {
			problem(w, fmt.Errorf("Confirmation required."))
			return
		}
		// Recheck ownership before cancellation: external processes are never stopped.
		q, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		info, e := modelDeleteDetails(q, a.Name)
		if e != nil {
			problem(w, e)
			return
		}
		if a.Backend != "" && a.Backend != info.Backend || a.Revision != "" && a.Revision != info.Revision {
			problem(w, fmt.Errorf("Model changed; refresh and retry"))
			return
		}
		if !info.Allowed || info.External && !a.AuthorizeExternal {
			problem(w, fmt.Errorf("External model deletion requires explicit service-owner authorization"))
			return
		}
		if a.CancelActive {
			s.Lock()
			if s.cancel != nil && s.cfg.Model == a.Name {
				s.cancel()
			}
			s.Unlock()
			for {
				s.Lock()
				busy := s.busy
				s.Unlock()
				if !busy {
					break
				}
				select {
				case <-q.Done():
					problem(w, q.Err())
					return
				case <-time.After(25 * time.Millisecond):
				}
			}
		}
		ctx, done, ok := s.acquire()
		if !ok {
			problem(w, fmt.Errorf("Another operation is running."))
			return
		}
		defer done()
		info, e = modelDeleteDetails(ctx, a.Name)
		if e != nil || !info.Allowed || a.Backend != "" && a.Backend != info.Backend || a.Revision != "" && a.Revision != info.Revision {
			if e == nil {
				e = fmt.Errorf("External model deletion requires explicit service-owner authorization")
			}
			problem(w, e)
			return
		}
		if backendName() == "llama.cpp" {
			e = deleteLlamaModel(ctx, a.Name)
		} else {
			e = modelOperation(ctx, "DELETE", "/api/delete", map[string]string{"model": a.Name})
			if e == nil {
				var remaining []localModel
				remaining, e = listEngine(ctx, "/api/tags")
				if e == nil {
					for _, model := range remaining {
						if model.Name == a.Name {
							e = fmt.Errorf("Model deletion was not confirmed by the backend")
							break
						}
					}
				}
			}
		}
		if e != nil {
			jsonOut(w, map[string]any{"error": localizedError(e.Error()), "technical": e.Error(), "partial": true, "retry": true})
			return
		}
		s.Lock()
		if s.cfg.Model == a.Name {
			s.hasConfig = false
			s.cfg = Config{}
		}
		s.Unlock()
		if preferredBackendModel() == a.Name {
			if e = clearBackendModel(a.Name); e != nil {
				problem(w, e)
				return
			}
		}
		jsonOut(w, map[string]bool{"ok": true})
	})
}
