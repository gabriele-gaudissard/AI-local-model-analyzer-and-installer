package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func findLlamaModel(name string) (ggufModel, error) {
	for _, m := range llamaModels() {
		if m.Name == name {
			return m, nil
		}
	}
	return ggufModel{}, fmt.Errorf("Model unavailable")
}
func saveLlamaModel(m ggufModel) error {
	raw, _ := json.Marshal(m)
	return atomicWrite(filepath.Join(appDir(), "gguf", digest([]byte(m.Name))+".json"), raw)
}
func deleteLlamaModel(ctx context.Context, name string) error {
	if e := releasePeerLlama(ctx); e != nil {
		return e
	}
	llamaMu.Lock()
	defer llamaMu.Unlock()
	m, e := findLlamaModel(name)
	if e != nil {
		raw, x := os.ReadFile(filepath.Join(appDir(), "model-deletions", digest([]byte(name))+".json"))
		if x != nil || json.Unmarshal(raw, &m) != nil || m.Name != name {
			return e
		}
	}
	if !hashPattern.MatchString(m.Hash) || m.File != m.Hash+".gguf" || m.ProjectorFile != "" && (!hashPattern.MatchString(m.ProjectorHash) || m.ProjectorFile != m.ProjectorHash+".gguf") {
		return fmt.Errorf("Invalid GGUF model registry")
	}
	files, e := os.ReadDir(filepath.Join(appDir(), "gguf"))
	if e != nil {
		return e
	}
	for _, f := range files {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".json") {
			continue
		}
		raw, e := os.ReadFile(filepath.Join(appDir(), "gguf", f.Name()))
		var record ggufModel
		if e != nil || json.Unmarshal(raw, &record) != nil || !hashPattern.MatchString(record.Hash) || record.File != record.Hash+".gguf" {
			return fmt.Errorf("Invalid GGUF model registry")
		}
	}
	if e = atomicWrite(filepath.Join(appDir(), "model-deletions", digest([]byte(name))+".json"), mustJSON(m)); e != nil {
		return e
	}
	if llamaLoaded == name {
		stopLlamaLocked()
	}
	metadata := filepath.Join(appDir(), "gguf", digest([]byte(name))+".json")
	if e = atomicWrite(filepath.Join(appDir(), "model-backups", digest([]byte(name))+".json"), mustJSON(m)); e != nil {
		return e
	}
	if e = os.Remove(metadata); e != nil && !os.IsNotExist(e) {
		return e
	}
	if e = finishModelImport(name); e != nil {
		return e
	}
	for _, candidate := range []string{m.File, m.ProjectorFile} {
		if candidate == "" {
			continue
		}
		shared, e := pendingModelImportReferences(candidate, name)
		if e != nil {
			return e
		}
		for _, other := range llamaModels() {
			if other.File == candidate || other.ProjectorFile == candidate {
				shared = true
			}
		}
		if !shared {
			if e = os.Remove(filepath.Join(appDir(), "gguf", candidate)); e != nil && !os.IsNotExist(e) {
				return fmt.Errorf("Model metadata removed but unshared weights could not be deleted: %w", e)
			}
		}
	}
	return os.Remove(filepath.Join(appDir(), "model-deletions", digest([]byte(name))+".json"))
}
func mustJSON(v any) []byte { raw, _ := json.Marshal(v); return raw }
func registerLlamaModels(mux *http.ServeMux, s *session) {
	mux.HandleFunc("/api/model/update-check", func(w http.ResponseWriter, r *http.Request) {
		var a struct{ Name string }
		if e := decode(w, r, &a); e != nil {
			problem(w, e)
			return
		}
		m, e := findLlamaModel(a.Name)
		if e != nil {
			problem(w, e)
			return
		}
		if m.SourceRepo == "" {
			problem(w, fmt.Errorf("Imported local models require an explicit replacement import"))
			return
		}
		v, e := resolveHubFile(r.Context(), m.SourceRepo, m.SourceFile)
		if e != nil {
			problem(w, e)
			return
		}
		jsonOut(w, map[string]any{"Available": v.Hash != m.Hash, "Hash": v.Hash, "Size": v.Size, "Reason": "A newer verified model file is available; original weights are retained"})
	})

	mux.HandleFunc("/api/model/projector", func(w http.ResponseWriter, r *http.Request) {
		var a struct{ Name, Path string }
		if e := decode(w, r, &a); e != nil {
			problem(w, e)
			return
		}
		ctx, done, ok := s.acquire()
		if !ok {
			problem(w, fmt.Errorf("Another operation is running."))
			return
		}
		defer done()
		m, e := findLlamaModel(a.Name)
		if e != nil {
			problem(w, e)
			return
		}
		meta, e := inspectGGUF(a.Path)
		if e != nil {
			problem(w, e)
			return
		}
		if meta.Architecture != "clip" && meta.Architecture != "siglip" {
			problem(w, fmt.Errorf("Select a compatible multimodal projector GGUF"))
			return
		}
		hash, e := fullDigest(ctx, a.Path)
		if e != nil {
			problem(w, e)
			return
		}
		target := filepath.Join(appDir(), "gguf", hash+".gguf")
		if e = copyVerified(ctx, a.Path, target, func(int64) {}); e != nil {
			problem(w, e)
			return
		}
		m.ProjectorFile = hash + ".gguf"
		m.ProjectorHash = hash
		if e = saveLlamaModel(m); e != nil {
			problem(w, e)
			return
		}
		stopLlama()
		jsonOut(w, m)
	})
	mux.HandleFunc("/api/model/unload", func(w http.ResponseWriter, r *http.Request) {
		_, done, ok := s.acquire()
		if !ok {
			problem(w, fmt.Errorf("Another operation is running."))
			return
		}
		defer done()
		if backendName() == "llama.cpp" {
			stopLlama()
			jsonOut(w, map[string]bool{"ok": true})
			return
		}
		problem(w, fmt.Errorf("Use Ollama model controls for this backend"))
	})
}
