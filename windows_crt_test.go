package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWindowsCRTPinsAndOfflineReadiness(t *testing.T) {
	m := pinnedWindowsCRT()
	if m.Size != 18863624 || m.ContainerOffset+m.ContainerSize > m.Size || !strings.HasPrefix(m.URL, "https://download.visualstudio.microsoft.com/") || !hashPattern.MatchString(m.Hash) || !hashPattern.MatchString(m.PayloadHash) {
		t.Fatalf("Invalid pinned Microsoft distribution: %+v", m)
	}
	seen := map[string]bool{}
	for _, f := range m.Files {
		if seen[f.Name] || filepath.Base(f.Name) != f.Name || !strings.HasSuffix(f.Name, ".dll") || f.Source != f.Name+"_amd64" || !hashPattern.MatchString(f.Hash) || f.Size <= 0 {
			t.Fatal("Invalid app-local dependency", f)
		}
		seen[f.Name] = true
	}
	for _, name := range []string{"msvcp140.dll", "vcruntime140.dll", "vcruntime140_1.dll"} {
		if !seen[name] {
			t.Fatal("Missing required library", name)
		}
	}
	dir := t.TempDir()
	if windowsCRTReady(context.Background(), dir) {
		t.Fatal("Empty directory is not an offline runtime")
	}
	for _, f := range m.Files {
		if err := os.WriteFile(filepath.Join(dir, f.Name), make([]byte, f.Size), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if windowsCRTReady(context.Background(), dir) {
		t.Fatal("Matching names and sizes cannot bypass integrity verification")
	}
	license, err := bundledLicenses.ReadFile("licenses/Microsoft-VC-Runtime-LICENSE.txt")
	if err != nil || digest(license) != "923d8b11a03c277d59f3262727abc7e422158f5243a5565d67d5c270c6b05e3c" {
		t.Fatal("Microsoft license provenance changed", err)
	}
	var independent crtDistribution
	if json.Unmarshal(windowsCRTManifest, &independent) != nil || len(independent.Files) != 12 {
		t.Fatal("Invalid manifest")
	}
}
