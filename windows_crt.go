package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"path/filepath"
)

// The original Microsoft download and each unmodified app-local DLL are pinned.
// No installer, MSI, registry operation or host runtime installation is executed.
//
//go:embed windows_crt.json
var windowsCRTManifest []byte

type crtFile struct {
	Source, Name, Hash string
	Size               int64
}
type crtDistribution struct {
	Schema                                             int
	Version, Platform, URL, Hash, Payload, PayloadHash string
	Size, ContainerOffset, ContainerSize               int64
	Files                                              []crtFile
}

func pinnedWindowsCRT() crtDistribution {
	var m crtDistribution
	if json.Unmarshal(windowsCRTManifest, &m) != nil || m.Schema != 1 || m.Platform != "windows-amd64" || len(m.Files) != 12 {
		panic("Invalid embedded Microsoft runtime manifest")
	}
	return m
}

func windowsCRTReady(ctx context.Context, dir string) bool {
	for _, f := range pinnedWindowsCRT().Files {
		p, st, err := regularBelow(dir, f.Name)
		if err != nil || st.Size() != f.Size {
			return false
		}
		h, err := fullDigest(ctx, p)
		if err != nil || h != f.Hash {
			return false
		}
	}
	return true
}

func checkCRTSource(ctx context.Context, dir string, f crtFile) (string, error) {
	p, st, err := regularBelow(dir, f.Source)
	if err != nil {
		return "", err
	}
	h, err := fullDigest(ctx, p)
	if err != nil || h != f.Hash || st.Size() != f.Size {
		return "", fmt.Errorf("Integrity verification failed: %s", filepath.Base(p))
	}
	return p, nil
}
