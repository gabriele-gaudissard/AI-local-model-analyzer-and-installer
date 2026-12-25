package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Native executable header/marker fixture, not an actual llama.cpp inference.
func TestLegacyCPUPinRetainedUntilExplicitVerifiedPreparation(t *testing.T) {
	if platformKey() == "darwin-amd64" {
		t.Skip("Intel retains its separately pinned official runtime")
	}
	defer temporaryPortable(t)()
	self, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile(self)
	if e != nil {
		t.Fatal(e)
	}
	root := appDir()
	old := filepath.Join(root, "runtime", "llama.cpp", platformKey(), "b13636-cpu")
	os.MkdirAll(old, 0700)
	binary := filepath.Join(old, filepath.Base(self))
	os.WriteFile(binary, raw, 0700)
	marker, _ := json.Marshal(filepath.Base(self))
	atomicWrite(filepath.Join(old, "verified.json"), marker)
	if got := installedLlamaRuntimeVersion(root); got != "b13636" {
		t.Fatal("app update lost prepared offline CPU pin", got)
	}
	a, e := llamaDistribution()
	if e != nil || !strings.Contains(a.Name, "b13636") {
		t.Fatal(a, e)
	}
	atomicWrite(runtimeSelectionPath(root), []byte("b13636"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = provisionLatestLlama(ctx, func(int64, int64) {}, true); e == nil {
		t.Fatal("canceled runtime preparation claimed success")
	}
	if got := installedLlamaRuntimeVersion(root); got != "b13636" {
		t.Fatal("failed preparation replaced selected CPU pin", got)
	}
	if _, e = os.Stat(filepath.Join(old, "verified.json")); e != nil {
		t.Fatal("failed repair removed working CPU marker", e)
	}
	if v := runtimePinOverride.Load(); v != nil && v.(string) != "" {
		t.Fatal("runtime override leaked across operations")
	}
}
