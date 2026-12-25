package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
)

var runtimePinOverride atomic.Value

func runtimeSelectionPath(root string) string {
	return filepath.Join(root, "runtime", "llama.cpp", platformKey(), "selected-version.txt")
}
func cachedLlamaCPU(root, version string) bool {
	dir := filepath.Join(root, "runtime", "llama.cpp", platformKey(), version+"-cpu")
	raw, e := os.ReadFile(filepath.Join(dir, "verified.json"))
	if e != nil || len(raw) > 8192 {
		return false
	}
	var relative string
	if json.Unmarshal(raw, &relative) != nil {
		return false
	}
	p, _, e := regularBelow(dir, relative)
	return e == nil && runtimeBinaryCompatible(p) == nil
}

// Updating the application alone must not replace a working offline CPU pin.
// New packages use the current reviewed pin. Explicit runtime preparation can
// upgrade an existing installation after downloading and validating that runtime.
func installedLlamaRuntimeVersion(root string) string {
	if raw, e := os.ReadFile(runtimeSelectionPath(root)); e == nil && len(raw) < 32 {
		v := strings.TrimSpace(string(raw))
		if v == llamaVersion || v == "b13636" {
			return v
		}
	}
	if cachedLlamaCPU(root, llamaVersion) {
		return llamaVersion
	}
	if cachedLlamaCPU(root, "b13636") {
		return "b13636"
	}
	return llamaVersion
}
func provisionLatestLlama(ctx context.Context, report func(int64, int64), repair ...bool) (string, error) {
	force := len(repair) > 0 && repair[0]
	if platformKey() == "darwin-amd64" {
		return provisionLlamaAtWithRepair(ctx, appDir(), report, force)
	}
	// Caller holds the installation mutation lock. The override is process-local;
	// another application role keeps its selected working runtime until commit.
	runtimePinOverride.Store(llamaVersion)
	defer runtimePinOverride.Store("")
	path, e := provisionLlamaAtWithRepair(ctx, appDir(), report, force)
	if e != nil {
		return "", e
	}
	if e = atomicWrite(runtimeSelectionPath(appDir()), []byte(llamaVersion)); e != nil {
		return "", e
	}
	return path, nil
}
