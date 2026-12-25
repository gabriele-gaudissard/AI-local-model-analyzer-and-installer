package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

func installLlamaCandidate(ctx context.Context, c Candidate, cfg Config, send func(any)) error {
	f, e := resolveLlamaCandidateFile(ctx, c)
	if e != nil {
		return e
	}
	if e = installLlamaFile(ctx, c.Model.Repo, f, cfg.Model, send); e != nil {
		return e
	}
	if e = saveConfig(cfg); e != nil {
		return e
	}
	_, e = installChatShortcut()
	return e
}

// Adding a model never changes the active model, settings, profiles or shortcuts.
func installLlamaFile(ctx context.Context, repo string, f hubFileVersion, name string, send func(any)) error {
	var e error
	if existing, e := findLlamaModel(name); e == nil {
		if existing.Hash != f.Hash {
			return fmt.Errorf("Model already installed; use the verified model update control")
		}
		if h, e := fullDigest(ctx, filepath.Join(appDir(), "gguf", existing.File)); e != nil || h != f.Hash {
			return fmt.Errorf("Model integrity verification failed")
		}
		if existing.Template == "" {
			path := filepath.Join(appDir(), "gguf", existing.File)
			meta, e := inspectGGUF(path)
			if e != nil {
				return e
			}
			template, e := installationModelChatTemplate(ctx, path, meta, repo, f.Revision, f.File)
			if e != nil {
				return e
			}
			if e = importLlama(ctx, path, name, func(status string) { send(map[string]any{"status": status}) }, template); e != nil {
				return e
			}
		}
		if e = saveModelNotices(ctx, repo, f.Revision, f.Hash); e != nil {
			return e
		}
		if _, e = provisionLlama(ctx, func(int64, int64) {}); e != nil {
			return e
		}
		send(map[string]any{"status": "Model already present"})
		return nil
	}
	path := filepath.Join(appDir(), "downloads", f.Hash+".gguf")
	destination := filepath.Join(appDir(), "gguf", f.Hash+".gguf")
	cached := false
	if h, e := fullDigest(ctx, destination); e == nil && h == f.Hash {
		path = destination
		cached = true
	}
	send(map[string]any{"status": "Downloading GGUF for integrated backend", "detail": bytesText(f.Size)})
	meter := transferMeter{}
	meter.sample(time.Now(), 0, f.Size)
	if !cached {
		send(map[string]any{"status": "Checking model compatibility before download"})
		compatibility, checkError := checkModelCompatibility(ctx, repo, f)
		send(map[string]any{"compatibility": compatibility})
		if checkError != nil {
			return checkError
		}
		if e = preflightDownloadStorage(path, f.Size); e != nil {
			return e
		}
		if e = downloadVerified(ctx, "https://huggingface.co/"+repo+"/resolve/"+url.PathEscape(f.Revision)+"/"+url.PathEscape(f.File), path, f.Hash, f.Size, func(n, total int64) {
			meter.sample(time.Now(), n, total)
			send(map[string]any{"status": "Downloading GGUF for integrated backend", "percent": pct(n, total), "completed": n, "total": total, "detail": bytesText(n) + " / " + bytesText(total) + " · " + normalizeUI(meter.status(time.Now()))})
		}); e != nil {
			return e
		}
	}
	meta, e := inspectGGUF(path)
	if e != nil {
		return e
	}
	template, e := installationModelChatTemplate(ctx, path, meta, repo, f.Revision, f.File)
	if e != nil {
		return e
	}
	if e = importLlama(ctx, path, name, func(status string) { send(map[string]any{"status": status}) }, template); e != nil {
		return e
	}
	m, e := findLlamaModel(name)
	if e != nil {
		return e
	}
	m.SourceRepo = repo
	m.SourceRevision = f.Revision
	m.SourceFile = f.File
	if e = saveLlamaModel(m); e != nil {
		return e
	}
	if e = saveModelNotices(ctx, repo, f.Revision, f.Hash); e != nil {
		return e
	}
	if path != destination {
		_ = os.Remove(path)
	}
	if _, e = provisionLlama(ctx, func(n, total int64) {
		send(map[string]any{"status": "Downloading integrated runtime", "percent": pct(n, total), "completed": n, "total": total})
	}); e != nil {
		return e
	}
	return nil
}
