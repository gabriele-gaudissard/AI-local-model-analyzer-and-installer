package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Repository/file identities are rechecked on installation. The client never
// supplies a download URL or an application filesystem path.
type modelFileChoice struct {
	hubFileVersion
	Name, Compatibility, Reason string
}

func modelImportName(file string) string {
	stem := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	var b strings.Builder
	for _, r := range stem {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	name := strings.Trim(b.String(), ".-_")
	if len(name) > 65 {
		name = name[:65]
	}
	if name == "" {
		name = "imported"
	}
	return name + "-" + digest([]byte(file))[:8] + ":latest"
}
func classifyModelFile(f hubFileVersion) modelFileChoice {
	c := modelFileChoice{hubFileVersion: f, Name: modelImportName(f.File), Compatibility: "Compatibility not verified", Reason: "Compatibility will be checked again after reading local GGUF metadata."}
	if auxiliaryGGUFFile(f.File) {
		c.Compatibility = "Incompatible"
		c.Reason = "This GGUF is an auxiliary MTP head or projector. Select the main model file instead."
	}
	if strings.Contains(strings.ToLower(f.File), "-of-") {
		c.Compatibility = "Incompatible"
		c.Reason = "This model requires split-file support. Do not load an individual part as a complete model."
	}
	return c
}
func currentModelDestination() string {
	if isPortable() {
		return "USB drive"
	}
	return "This PC"
}
func registerModelManager(mux *http.ServeMux, s *session) {
	registerModelTemplateUpload(mux, s)
	mux.HandleFunc("/api/model/catalog", func(w http.ResponseWriter, r *http.Request) {
		var a struct{ Query, Repo string }
		if e := decode(w, r, &a); e != nil {
			problem(w, e)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
		defer cancel()
		if a.Repo != "" {
			files, e := hubModelFiles(ctx, a.Repo)
			if e != nil {
				problem(w, e)
				return
			}
			out := []modelFileChoice{}
			for _, f := range files {
				if strings.EqualFold(filepath.Ext(f.File), ".gguf") {
					out = append(out, classifyModelFile(f))
				}
			}
			jsonOut(w, map[string]any{"Files": out, "Destination": currentModelDestination(), "Directory": filepath.Join(appDir(), "gguf"), "Backend": backendName()})
			return
		}
		term := strings.TrimSpace(a.Query)
		if len(term) < 2 || len(term) > 120 {
			problem(w, fmt.Errorf("Enter a model name or repository."))
			return
		}
		if repoPattern.MatchString(term) && !strings.Contains(term, "..") {
			jsonOut(w, map[string]any{"Repositories": []string{term}})
			return
		}
		rows, e := queryHub(ctx, hubQuery{"search", term, "downloads"})
		if e != nil {
			problem(w, e)
			return
		}
		repositories := []string{}
		seen := map[string]bool{}
		for _, row := range rows {
			if repoPattern.MatchString(row.ID) && !seen[row.ID] && strings.Contains(strings.ToLower(row.ID), "gguf") {
				repositories = append(repositories, row.ID)
				seen[row.ID] = true
				if len(repositories) == 30 {
					break
				}
			}
		}
		jsonOut(w, map[string]any{"Repositories": repositories})
	})
	mux.HandleFunc("/api/model/check", func(w http.ResponseWriter, r *http.Request) {
		var a struct{ Repo, File string }
		if e := decode(w, r, &a); e != nil {
			problem(w, e)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
		defer cancel()
		f, e := resolveHubFile(ctx, a.Repo, a.File)
		if e != nil {
			problem(w, e)
			return
		}
		choice := classifyModelFile(f)
		if choice.Compatibility == "Incompatible" {
			problem(w, fmt.Errorf("%s", choice.Reason))
			return
		}
		c, e := checkModelCompatibility(ctx, a.Repo, f)
		if e != nil {
			problem(w, e)
			return
		}
		jsonOut(w, c)
	})
	mux.HandleFunc("/api/model/add", func(w http.ResponseWriter, r *http.Request) {
		var a struct {
			Repo, File, Revision, Hash string
			Size                       int64
			AcceptedUnverified         bool
		}
		if e := decode(w, r, &a); e != nil {
			problem(w, e)
			return
		}
		if backendName() != "llama.cpp" {
			problem(w, fmt.Errorf("Select the integrated backend to add a GGUF model here. Existing Ollama models remain available."))
			return
		}
		ctx, done, ok := s.acquire()
		if !ok {
			problem(w, fmt.Errorf("Another operation is running."))
			return
		}
		defer done()
		f, e := resolveHubFile(ctx, a.Repo, a.File)
		if e != nil {
			problem(w, e)
			return
		}
		choice := classifyModelFile(f)
		if choice.Compatibility == "Incompatible" {
			problem(w, fmt.Errorf("%s", choice.Reason))
			return
		}
		if !a.AcceptedUnverified || f.Revision != a.Revision || f.Hash != a.Hash || f.Size != a.Size {
			problem(w, fmt.Errorf("Model selection changed. Review the file and download size again."))
			return
		}
		send := stream(w)
		if e = installLlamaFile(ctx, a.Repo, f, choice.Name, send); e != nil {
			send(storageErrorEvent(e))
			return
		}
		send(map[string]any{"done": true, "status": "Model added. Existing conversation and settings are unchanged.", "model": choice.Name})
	})
	// A browser file picker reads a user-selected file directly. Application
	// staging and partial bytes stay inside the current installation, including USB.
	mux.HandleFunc("/api/model/upload", func(w http.ResponseWriter, r *http.Request) {
		if backendName() != "llama.cpp" {
			problem(w, fmt.Errorf("Select the integrated backend to add a GGUF model here. Existing Ollama models remain available."))
			return
		}
		file := r.URL.Query().Get("file")
		size, e := strconv.ParseInt(r.URL.Query().Get("size"), 10, 64)
		if e != nil || size < 32 || size > 1<<40 || len(file) > 512 || !strings.EqualFold(filepath.Ext(file), ".gguf") || auxiliaryGGUFFile(file) {
			problem(w, fmt.Errorf("Invalid GGUF path or model name."))
			return
		}
		ctx, done, ok := s.acquire()
		if !ok {
			problem(w, fmt.Errorf("Another operation is running."))
			return
		}
		defer done()
		id, e := newConversationID()
		if e != nil {
			problem(w, e)
			return
		}
		dir := filepath.Join(appDir(), "downloads", "imports")
		path := filepath.Join(dir, id+".gguf")
		if e = preflightDownloadStorage(path, size); e != nil {
			problem(w, e)
			return
		}
		if e = os.MkdirAll(dir, 0700); e != nil {
			problem(w, e)
			return
		}
		partial := path + ".partial"
		f, e := os.OpenFile(partial, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			problem(w, e)
			return
		}
		n, e := io.Copy(f, io.LimitReader(cancelReader{ctx, r.Body}, size+1))
		if e == nil && n != size {
			e = fmt.Errorf("Incomplete GGUF upload. The partial file was retained on the selected destination.")
		}
		if e == nil {
			e = f.Sync()
		}
		ce := f.Close()
		if e == nil {
			e = ce
		}
		if e != nil {
			problem(w, e)
			return
		}
		if e = os.Rename(partial, path); e != nil {
			problem(w, e)
			return
		}
		if e = importLlama(ctx, path, modelImportName(file), func(string) {}); e != nil {
			problem(w, e)
			return
		}
		// Only this application-created, fully imported staging copy is removed.
		if e = os.Remove(path); e != nil && !os.IsNotExist(e) {
			problem(w, e)
			return
		}
		jsonOut(w, map[string]any{"ok": true, "model": modelImportName(file), "Destination": currentModelDestination(), "status": "Model added. Existing conversation and settings are unchanged."})
	})
}
