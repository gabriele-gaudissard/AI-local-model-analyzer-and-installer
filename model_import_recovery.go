package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type modelImportJournal struct {
	Schema int
	Model  ggufModel
}

func modelImportJournalPath(name string) string {
	return filepath.Join(appDir(), "model-imports", digest([]byte(name))+".json")
}
func validImportJournal(j modelImportJournal) bool {
	return j.Schema == 1 && (importName.MatchString(j.Model.Name) || validModelTag(j.Model.Name)) && hashPattern.MatchString(j.Model.Hash) && j.Model.File == j.Model.Hash+".gguf" && j.Model.Size > 0 && j.Model.Architecture != "" && j.Model.Template != "" && (j.Model.TemplateHash == "" || j.Model.TemplateHash == digest([]byte(j.Model.Template))) && j.Model.ProjectorFile == ""
}
func beginModelImport(m ggufModel) error {
	j := modelImportJournal{1, m}
	if !validImportJournal(j) {
		return fmt.Errorf("Invalid GGUF model registry")
	}
	if _, e := os.Stat(filepath.Join(appDir(), "model-deletions", digest([]byte(m.Name))+".json")); e == nil {
		return fmt.Errorf("Model deletion is pending. Finish deletion before importing this identity.")
	} else if !os.IsNotExist(e) {
		return e
	}
	p := modelImportJournalPath(m.Name)
	if raw, e := os.ReadFile(p); e == nil {
		var old modelImportJournal
		if len(raw) > 1<<20 || json.Unmarshal(raw, &old) != nil || !validImportJournal(old) || old.Model.Name != m.Name || old.Model.Hash != m.Hash {
			return fmt.Errorf("Model import checkpoint conflicts with the selected file")
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	return atomicWrite(p, mustJSON(j))
}
func finishModelImport(name string) error {
	p := modelImportJournalPath(name)
	raw, e := os.ReadFile(p)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	var pending modelImportJournal
	if len(raw) > 1<<20 || json.Unmarshal(raw, &pending) != nil || !validImportJournal(pending) || pending.Model.Name != name {
		return fmt.Errorf("Invalid model import checkpoint")
	}

	if e := os.Remove(p); e != nil {
		if os.IsNotExist(e) {
			return nil
		}
		return e
	}
	return syncStorageDirectory(filepath.Dir(p))
}

func pendingModelImportReferences(file, excluded string) (bool, error) {
	dir := filepath.Join(appDir(), "model-imports")
	entries, e := os.ReadDir(dir)
	if os.IsNotExist(e) {
		return false, nil
	}
	if e != nil {
		return false, e
	}
	if len(entries) > 128 {
		return false, fmt.Errorf("Too many pending model imports. Inspect recovery data before continuing.")
	}
	for _, entry := range entries {
		p, info, e := regularBelow(dir, entry.Name())
		if e != nil || info.Size() > 1<<20 {
			return false, fmt.Errorf("Invalid model import checkpoint")
		}
		raw, e := os.ReadFile(p)
		if e != nil {
			return false, e
		}
		var j modelImportJournal
		if json.Unmarshal(raw, &j) != nil || !validImportJournal(j) {
			return false, fmt.Errorf("Invalid model import checkpoint")
		}
		if j.Model.Name != excluded && j.Model.File == file {
			return true, nil
		}
	}
	return false, nil
}
func recoverModelImports(ctx context.Context) error {
	dir := filepath.Join(appDir(), "model-imports")
	entries, e := os.ReadDir(dir)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	if len(entries) > 128 {
		return fmt.Errorf("Too many pending model imports. Inspect recovery data before continuing.")
	}
	for _, entry := range entries {
		if e = ctx.Err(); e != nil {
			return e
		}
		p, info, e := regularBelow(dir, entry.Name())
		if e != nil || info.Size() > 1<<20 {
			return fmt.Errorf("Invalid model import checkpoint")
		}
		raw, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		var j modelImportJournal
		if json.Unmarshal(raw, &j) != nil || !validImportJournal(j) || entry.Name() != filepath.Base(modelImportJournalPath(j.Model.Name)) {
			return fmt.Errorf("Invalid model import checkpoint")
		}
		m := j.Model
		if _, e = os.Stat(filepath.Join(appDir(), "model-deletions", digest([]byte(m.Name))+".json")); e == nil {
			continue
		} else if !os.IsNotExist(e) {
			return e
		}
		path, st, e := regularBelow(filepath.Join(appDir(), "gguf"), m.File)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		if st.Size() != m.Size {
			return fmt.Errorf("Pending model import is incomplete; original records were preserved")
		}
		hash, e := fullDigest(ctx, path)
		if e != nil {
			return e
		}
		if hash != m.Hash {
			return fmt.Errorf("Model integrity verification failed")
		}
		if _, e = inspectCompleteGGUF(path); e != nil {
			return e
		}
		registry := filepath.Join(appDir(), "gguf", digest([]byte(m.Name))+".json")
		if _, e = os.Lstat(registry); e == nil {
			existing, findError := findLlamaModel(m.Name)
			if findError != nil || existing.Hash != m.Hash {
				return fmt.Errorf("Model import checkpoint conflicts with the selected file")
			}
		} else if os.IsNotExist(e) {
			if e = saveLlamaModel(m); e != nil {
				return e
			}
		} else {
			return e
		}
		if e = finishModelImport(m.Name); e != nil {
			return e
		}
	}
	return nil
}
