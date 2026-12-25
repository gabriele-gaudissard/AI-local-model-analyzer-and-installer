package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
)

type modelCompatibility struct {
	State, Reason, Architecture, RuntimeVersion string
	Context                                     uint64
	FileSize                                    int64
	MetadataPreview, FullIntegrityVerified      bool
}

var modelPreviewCache = struct {
	sync.Mutex
	Values map[string]ggufMetadata
}{Values: map[string]ggufMetadata{}}

func previewModelMetadata(ctx context.Context, repo string, f hubFileVersion) (ggufMetadata, error) {
	modelPreviewCache.Lock()
	cached, ok := modelPreviewCache.Values[f.Hash]
	modelPreviewCache.Unlock()
	if ok {
		return cached, nil
	}
	req, e := http.NewRequestWithContext(ctx, "GET", "https://huggingface.co/"+repo+"/resolve/"+url.PathEscape(f.Revision)+"/"+url.PathEscape(f.File), nil)
	if e != nil {
		return ggufMetadata{}, e
	}
	req.Header.Set("Range", "bytes=0-33554431")
	req.Header.Set("Accept-Encoding", "identity")
	r, e := hfClient.Do(req)
	if e != nil {
		return ggufMetadata{}, e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 && r.StatusCode != 206 {
		return ggufMetadata{}, fmt.Errorf("Model metadata preview HTTP %d", r.StatusCode)
	}
	if r.StatusCode == 206 && !strings.HasPrefix(r.Header.Get("Content-Range"), "bytes 0-") {
		return ggufMetadata{}, fmt.Errorf("Invalid model metadata range")
	}
	// At most32MiB is read into memory, even if a server ignores Range. No model
	// or partial model bytes are staged on the host as part of this preview.
	raw, e := io.ReadAll(io.LimitReader(r.Body, 32<<20))
	if e != nil {
		return ggufMetadata{}, e
	}
	m, _, e := readGGUFHeader(bytes.NewReader(raw))
	if e != nil {
		return m, e
	}
	modelPreviewCache.Lock()
	defer modelPreviewCache.Unlock()
	if len(modelPreviewCache.Values) >= 64 {
		modelPreviewCache.Values = map[string]ggufMetadata{}
	}
	modelPreviewCache.Values[f.Hash] = m
	return m, nil
}
func checkModelCompatibility(ctx context.Context, repo string, f hubFileVersion) (modelCompatibility, error) {
	c := modelCompatibility{State: "Compatibility not verified", Reason: "Compatibility will be checked again after reading local GGUF metadata.", RuntimeVersion: llamaRuntimeVersion(), FileSize: f.Size}
	if e := preflightDownloadStorage(filepathModelDownload(f.Hash), f.Size); e != nil {
		return c, e
	}
	m, e := previewModelMetadata(ctx, repo, f)
	if e != nil {
		if ctx.Err() != nil {
			return c, ctx.Err()
		}
		return c, nil
	}
	c.MetadataPreview = true
	c.Architecture = m.Architecture
	c.Context = m.Context
	if e = validateLlamaArchitecture(m); e != nil {
		c.State = "Incompatible"
		c.Reason = e.Error()
		return c, e
	}
	if m.Type != "" && m.Type != "model" {
		e = fmt.Errorf("This GGUF is an auxiliary MTP head or projector. Select the main model file instead.")
	}
	if m.SplitCount > 1 {
		e = fmt.Errorf("This model requires split-file support. Do not load an individual part as a complete model.")
	}
	if e != nil {
		c.State = "Incompatible"
		c.Reason = e.Error()
		return c, e
	}
	if m.Template == "" {
		if _, e = repositoryModelChatTemplate(ctx, repo, f.Revision, f.File, true); e != nil {
			// A repository that is unavailable is not evidence that the weights
			// themselves are incompatible. Stop before downloading them, and keep
			// the precise missing/ambiguous/source failure for user review.
			c.Reason = e.Error()
			return c, e
		}
		c.Reason = "A model-provided chat template will be integrated automatically. Loading still requires local validation."
	}
	// Architecture names and template presence are not a successful load test.
	// Tensor integrity, actual quantization and memory use need local validation.
	return c, nil
}

func filepathModelDownload(hash string) string {
	return filepath.Join(appDir(), "downloads", hash+".gguf")
}
