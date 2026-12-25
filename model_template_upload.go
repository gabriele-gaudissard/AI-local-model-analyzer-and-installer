package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type modelUploadFile struct {
	Name string
	Size int64
}

func preflightModelUpload(dir string, sizes []int64) error {
	var total, largest uint64
	for _, size := range sizes {
		total += uint64(size)
		if uint64(size) > largest {
			largest = uint64(size)
		}
	}
	if e := preflightTransferStorage(filepath.Join(dir, "upload-check"), int64(largest), ""); e != nil {
		return e
	}
	existing := dir
	for {
		if _, e := os.Stat(existing); e == nil {
			break
		} else if !os.IsNotExist(e) {
			return e
		}
		next := filepath.Dir(existing)
		if next == existing {
			return os.ErrNotExist
		}
		existing = next
	}
	_, e := preflightStorage(existing, total+(64<<20), largest, true)
	return e
}

func validModelUploadName(name string) bool {
	return name != "" && len(name) <= 240 && name != "." && !strings.ContainsAny(name, "/\\\x00\r\n") && filepath.Base(name) == name
}
func modelTemplateUploadName(name string) bool {
	n := strings.ToLower(name)
	return n == "tokenizer_config.json" || n == "chat_template.json" || n == "chat_template.jinja" || strings.HasSuffix(n, ".chat_template.jinja")
}
func validateModelUploadFiles(files []modelUploadFile) error {
	if len(files) == 0 || len(files) > 24 {
		return fmt.Errorf("Select GGUF models and their model-provided template files.")
	}
	names := map[string]bool{}
	models, generic := 0, false
	for _, f := range files {
		n := strings.ToLower(f.Name)
		if !validModelUploadName(f.Name) || names[n] || f.Size <= 0 || f.Size > 1<<40 {
			return fmt.Errorf("Invalid model import file selection.")
		}
		names[n] = true
		if strings.EqualFold(filepath.Ext(f.Name), ".gguf") {
			if auxiliaryGGUFFile(f.Name) {
				return fmt.Errorf("This GGUF is an auxiliary MTP head or projector. Select the main model file instead.")
			}
			models++
		} else if modelTemplateUploadName(f.Name) && f.Size <= maxModelTemplateConfig {
			if n == "tokenizer_config.json" || n == "chat_template.jinja" || n == "chat_template.json" {
				generic = true
			}
		} else {
			return fmt.Errorf("Select GGUF models and their model-provided template files.")
		}
	}
	if models == 0 || (models > 1 && generic) {
		return fmt.Errorf("Import one model with its shared template, or use a separate filename.chat_template.jinja for each model.")
	}
	return nil
}

// MultipartReader streams selected files directly into the installation. Do not
// use ParseMultipartForm: its spill directory can be on the host in Portable mode.
func registerModelTemplateUpload(mux *http.ServeMux, s *session) {
	mux.HandleFunc("/api/model/upload-bundle", func(w http.ResponseWriter, r *http.Request) {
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
		reader, e := r.MultipartReader()
		if e != nil {
			problem(w, fmt.Errorf("Invalid model import file selection."))
			return
		}
		manifest, e := reader.NextPart()
		if e != nil || manifest.FormName() != "manifest" || manifest.FileName() != "" {
			problem(w, fmt.Errorf("Invalid model import file selection."))
			return
		}
		raw, e := io.ReadAll(io.LimitReader(manifest, 8193))
		manifest.Close()
		var files []modelUploadFile
		if e != nil || len(raw) > 8192 || json.Unmarshal(raw, &files) != nil {
			problem(w, fmt.Errorf("Invalid model import file selection."))
			return
		}
		if e = validateModelUploadFiles(files); e != nil {
			problem(w, e)
			return
		}
		id, e := newConversationID()
		if e != nil {
			problem(w, e)
			return
		}
		dir := filepath.Join(appDir(), "downloads", "imports", id)
		// Check all declared files before writing any of them, including FAT32's
		// individual-file limit, and reserve aggregate staging space.
		sizes := []int64{}
		for _, f := range files {
			sizes = append(sizes, f.Size)
		}
		if e = preflightModelUpload(dir, sizes); e != nil {
			problem(w, e)
			return
		}
		if e = os.MkdirAll(dir, 0700); e != nil {
			problem(w, e)
			return
		}
		// Require sidecars first so every model has its own complete configuration
		// available before registration. No model is registered during body transfer.
		ordered := []modelUploadFile{}
		for _, f := range files {
			if modelTemplateUploadName(f.Name) {
				ordered = append(ordered, f)
			}
		}
		for _, f := range files {
			if strings.EqualFold(filepath.Ext(f.Name), ".gguf") {
				ordered = append(ordered, f)
			}
		}
		for _, f := range ordered {
			part, err := reader.NextPart()
			if err != nil {
				problem(w, fmt.Errorf("Incomplete GGUF upload. The partial file was retained on the selected destination."))
				return
			}
			if part.FormName() != "files" || part.FileName() != f.Name {
				part.Close()
				problem(w, fmt.Errorf("Invalid model import file selection."))
				return
			}
			dest := filepath.Join(dir, f.Name)
			partial := dest + ".partial"
			output, err := os.OpenFile(partial, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if err != nil {
				problem(w, err)
				return
			}
			n, err := io.Copy(output, io.LimitReader(cancelReader{ctx, part}, f.Size+1))
			if err == nil && n != f.Size {
				err = fmt.Errorf("Incomplete GGUF upload. The partial file was retained on the selected destination.")
			}
			if err == nil {
				err = output.Sync()
			}
			ce := output.Close()
			if err == nil {
				err = ce
			}
			part.Close()
			if err == nil {
				err = os.Rename(partial, dest)
			}
			if err != nil {
				problem(w, err)
				return
			}
		}
		if extra, err := reader.NextPart(); err != io.EOF {
			if extra != nil {
				extra.Close()
			}
			problem(w, fmt.Errorf("Invalid model import file selection."))
			return
		}
		added := []string{}
		for _, f := range ordered {
			if !strings.EqualFold(filepath.Ext(f.Name), ".gguf") {
				continue
			}
			name := modelImportName(f.Name)
			if e = importLlama(ctx, filepath.Join(dir, f.Name), name, func(string) {}); e != nil {
				result := storageErrorEvent(e)
				result["Added"] = added
				result["Destination"] = currentModelDestination()
				jsonOut(w, result)
				return
			}
			added = append(added, name)
		}
		// Retain small supplied sidecars as provenance/recovery data. Fully imported
		// weights were moved into the canonical store, never duplicated on the PC.
		jsonOut(w, map[string]any{"ok": true, "Added": added, "Destination": currentModelDestination(), "status": "Model added. Existing conversation and settings are unchanged."})
	})
}
