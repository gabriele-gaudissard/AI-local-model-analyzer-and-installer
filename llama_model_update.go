package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
)

type hubFileVersion struct {
	Revision, File, Hash string
	Size                 int64
}

func hubModelFiles(ctx context.Context, repo string) ([]hubFileVersion, error) {
	if !repoPattern.MatchString(repo) || strings.Contains(repo, "..") {
		return nil, fmt.Errorf("Invalid model repository")
	}
	req, e := http.NewRequestWithContext(ctx, "GET", "https://huggingface.co/api/models/"+repo+"?blobs=true", nil)
	if e != nil {
		return nil, e
	}
	r, e := hfClient.Do(req)
	if e != nil {
		return nil, e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("Model metadata HTTP %d", r.StatusCode)
	}
	var meta struct {
		SHA   string `json:"sha"`
		Files []struct {
			Name string `json:"rfilename"`
			LFS  struct {
				SHA256 string `json:"sha256"`
				Size   int64  `json:"size"`
			} `json:"lfs"`
		} `json:"siblings"`
	}
	if e = json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&meta); e != nil {
		return nil, e
	}
	if len(meta.SHA) != 40 {
		return nil, fmt.Errorf("Invalid model revision")
	}
	var out []hubFileVersion
	for _, f := range meta.Files {
		if hashPattern.MatchString(f.LFS.SHA256) && f.LFS.Size > 0 {
			out = append(out, hubFileVersion{meta.SHA, f.Name, f.LFS.SHA256, f.LFS.Size})
		}
	}
	return out, nil
}
func resolveHubFile(ctx context.Context, repo, file string) (hubFileVersion, error) {
	files, e := hubModelFiles(ctx, repo)
	if e != nil {
		return hubFileVersion{}, e
	}
	for _, f := range files {
		if f.File == file {
			return f, nil
		}
	}
	return hubFileVersion{}, fmt.Errorf("Remote model file has no verified integrity metadata")
}
func resolveLlamaCandidateFile(ctx context.Context, c Candidate) (hubFileVersion, error) {
	files, e := hubModelFiles(ctx, c.Model.Repo)
	if e != nil {
		return hubFileVersion{}, e
	}
	var found []hubFileVersion
	for _, f := range files {
		n := strings.ToUpper(f.File)
		q := strings.ToUpper(c.Quant.Name)
		if auxiliaryGGUFFile(f.File) || strings.Contains(n, "/") {
			continue
		}
		if strings.HasSuffix(n, "."+q+".GGUF") || strings.HasSuffix(n, "-"+q+".GGUF") || strings.HasSuffix(n, "_"+q+".GGUF") {
			found = append(found, f)
		}
	}
	if len(found) != 1 {
		return hubFileVersion{}, fmt.Errorf("Main model file or trustworthy integrity metadata unavailable")
	}
	return found[0], nil
}
func updateLlamaModel(ctx context.Context, name, expectedHash string, send func(any)) error {
	if e := releasePeerLlama(ctx); e != nil {
		return e
	}
	m, e := findLlamaModel(name)
	if e != nil {
		return e
	}
	if m.SourceRepo == "" || m.SourceFile == "" {
		return fmt.Errorf("Imported local models require an explicit replacement import")
	}
	remote, e := resolveHubFile(ctx, m.SourceRepo, m.SourceFile)
	if e != nil {
		return e
	}
	if remote.Hash != expectedHash {
		return fmt.Errorf("Model update changed; check and confirm the new version again")
	}
	if remote.Hash == m.Hash {
		return nil
	}
	free, _, spaceError := portableDisk(appDir())
	if spaceError != nil || free < uint64(remote.Size)+(64<<20) {
		return fmt.Errorf("Insufficient space for model update; original model retained")
	}
	dest := filepath.Join(appDir(), "gguf", remote.Hash+".gguf")
	if e = downloadVerified(ctx, "https://huggingface.co/"+m.SourceRepo+"/resolve/"+url.PathEscape(remote.Revision)+"/"+url.PathEscape(remote.File), dest, remote.Hash, remote.Size, func(n, total int64) {
		send(map[string]any{"status": "Downloading GGUF for integrated backend", "percent": pct(n, total), "detail": bytesText(n) + " / " + bytesText(total)})
	}); e != nil {
		return e
	}
	meta, e := inspectCompleteGGUF(dest)
	if e != nil {
		return e
	}
	if e = validateLlamaArchitecture(meta); e != nil {
		return e
	}
	template, e := installationModelChatTemplate(ctx, dest, meta, m.SourceRepo, remote.Revision, remote.File)
	if e != nil {
		return e
	}
	if e = atomicWrite(filepath.Join(appDir(), "model-backups", digest([]byte(m.Name))+"-"+m.Hash+".json"), mustJSON(m)); e != nil {
		return e
	}
	m.Hash = remote.Hash
	m.File = remote.Hash + ".gguf"
	m.Size = remote.Size
	m.SourceRevision = remote.Revision
	m.Architecture = meta.Architecture
	applyModelChatTemplate(&m, template)
	m.Context = meta.Context
	m.Quant = meta.Quant
	m.Embedding = meta.Embedding
	// Preserve the previous projector on disk, but require explicit reattachment
	// rather than assuming it is compatible with changed language weights.
	m.ProjectorFile = ""
	m.ProjectorHash = ""
	if e = saveModelNotices(ctx, m.SourceRepo, remote.Revision, m.Hash); e != nil {
		return e
	}
	stopLlama()
	return saveLlamaModel(m)
}
