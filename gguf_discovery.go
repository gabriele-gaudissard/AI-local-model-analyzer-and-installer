package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type ggufObservation struct {
	Size               int64
	Modified           time.Time
	Since              time.Time
	State, Error, Name string
}
type ggufDiscovery struct {
	mu           sync.Mutex
	observations map[string]ggufObservation
}

var modelDiscovery = ggufDiscovery{observations: map[string]ggufObservation{}}

func protectedManagedGGUFs() (map[string]bool, error) {
	out := map[string]bool{}
	for _, dir := range []string{filepath.Join(appDir(), "gguf"), filepath.Join(appDir(), "model-backups"), filepath.Join(appDir(), "model-deletions")} {
		entries, e := os.ReadDir(dir)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return nil, e
		}
		for _, entry := range entries {
			stem := strings.TrimSuffix(entry.Name(), ".json")
			parts := strings.Split(stem, "-")
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") || len(parts) > 2 || !hashPattern.MatchString(parts[0]) {
				continue
			}
			raw, e := os.ReadFile(filepath.Join(dir, entry.Name()))
			var m ggufModel
			if e != nil || len(raw) > 1<<20 || json.Unmarshal(raw, &m) != nil || !hashPattern.MatchString(m.Hash) || m.File != m.Hash+".gguf" {
				return nil, fmt.Errorf("Invalid GGUF model registry")
			}
			out[m.File] = true
			if m.ProjectorFile != "" {
				out[m.ProjectorFile] = true
			}
		}
	}
	return out, nil
}

func dedicatedGGUFDirectories() []string {
	dirs := []string{filepath.Join(appDir(), "gguf"), filepath.Join(appDir(), "gguf", "inbox")}
	if isPortable() {
		dirs = append(dirs, filepath.Join(portableRoot, "models"), filepath.Join(portableRoot, "models", "gguf"))
	}
	return dirs
}
func (d *ggufDiscovery) scan(ctx context.Context, now time.Time) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.observations == nil {
		d.observations = map[string]ggufObservation{}
	}
	if e := recoverModelImports(ctx); e != nil {
		return e
	}
	protected, e := protectedManagedGGUFs()
	if e != nil {
		return e
	}
	seen := map[string]bool{}
	known := map[string]bool{}
	for _, m := range llamaModels() {
		if st, e := os.Stat(filepath.Join(appDir(), "gguf", m.File)); e == nil && st.Mode().IsRegular() && st.Size() == m.Size {
			known[m.Hash] = true
		}
	}
	for _, dir := range dedicatedGGUFDirectories() {
		entries, e := os.ReadDir(dir)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		for _, entry := range entries {
			if e = ctx.Err(); e != nil {
				return e
			}
			name := entry.Name()
			if !strings.EqualFold(filepath.Ext(name), ".gguf") || entry.IsDir() {
				continue
			}
			// Preserve referenced weights and actual retained backups. An unknown
			// user-supplied hash filename remains discoverable without renaming it.
			if dir == filepath.Join(appDir(), "gguf") && protected[name] {
				continue
			}
			path := filepath.Join(dir, name)
			seen[path] = true
			_, info, e := regularBelow(dir, name)
			if e != nil {
				d.observations[path] = ggufObservation{State: "Incompatible", Error: "Symbolic links and non-regular model files are not imported automatically."}
				continue
			}
			prior, exists := d.observations[path]
			if !exists || prior.Size != info.Size() || !prior.Modified.Equal(info.ModTime()) {
				d.observations[path] = ggufObservation{Size: info.Size(), Modified: info.ModTime(), Since: now, State: "Copy in progress or awaiting verification"}
				continue
			}
			if now.Sub(prior.Since) < 5*time.Second || now.Sub(info.ModTime()) < 5*time.Second || prior.State == "Duplicate model" || prior.State == "Incompatible" {
				continue
			}
			if auxiliaryGGUFFile(name) {
				prior.State = "Incompatible"
				prior.Error = "This GGUF is an auxiliary MTP head or projector. Select the main model file instead."
				d.observations[path] = prior
				continue
			}
			if _, e = inspectCompleteGGUF(path); e != nil {
				prior.State = "Compatibility not verified"
				prior.Error = e.Error()
				d.observations[path] = prior
				continue
			}
			hash, e := fullDigest(ctx, path)
			if e != nil {
				return e
			}
			current, e := os.Stat(path)
			if e != nil || !os.SameFile(info, current) || current.Size() != info.Size() || !current.ModTime().Equal(info.ModTime()) {
				delete(d.observations, path)
				continue
			}
			if known[hash] {
				prior.State = "Duplicate model"
				prior.Error = ""
				d.observations[path] = prior
				continue
			}
			modelName := modelImportName(name)
			if e = importLlama(ctx, path, modelName, func(string) {}); e != nil {
				prior.State = "Compatibility not verified"
				prior.Error = e.Error()
				d.observations[path] = prior
				continue
			}
			known[hash] = true
			prior.State = "Registered"
			prior.Name = modelName
			prior.Error = ""
			d.observations[path] = prior
		}
	}
	for path := range d.observations {
		if !seen[path] {
			delete(d.observations, path)
		}
	}
	return nil
}
func (d *ggufDiscovery) view() map[string]ggufObservation {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := map[string]ggufObservation{}
	for path, v := range d.observations {
		out[path] = v
	}
	return out
}
func startModelDiscoveryWorker(s *session) func() {
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		tick := time.NewTicker(10 * time.Second)
		defer tick.Stop()
		scan := func() {
			if backendName() != "llama.cpp" {
				return
			}
			work, done, ok := s.acquireOperation(true)
			if !ok {
				return
			}
			defer done()
			q, stop := context.WithCancel(work)
			defer stop()
			unlink := context.AfterFunc(ctx, stop)
			defer unlink()
			_ = modelDiscovery.scan(q, time.Now())
		}
		first := time.NewTimer(2 * time.Second)
		defer first.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-first.C:
				scan()
			case <-tick.C:
				scan()
			}
		}
	}()
	return func() { cancel(); <-finished }
}
func registerModelDiscovery(mux *http.ServeMux, s *session) {
	mux.HandleFunc("/api/model/scan", func(w http.ResponseWriter, r *http.Request) {
		ctx, done, ok := s.acquire()
		if !ok {
			problem(w, fmt.Errorf("Another operation is running."))
			return
		}
		defer done()
		if backendName() == "llama.cpp" {
			if e := modelDiscovery.scan(ctx, time.Now()); e != nil {
				problem(w, e)
				return
			}
		}
		jsonOut(w, map[string]any{"Directories": dedicatedGGUFDirectories(), "Files": modelDiscovery.view(), "Destination": currentModelDestination()})
	})
}
