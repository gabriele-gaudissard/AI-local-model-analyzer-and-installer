package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeDiagnosticsClassifyOnlySupportedEvidence(t *testing.T) {
	cases := map[string]string{"unknown model architecture: future": "unsupported_architecture", "unsupported tensor type 999": "unsupported_quantization", "unknown tokenizer: future": "unsupported_tokenizer", "error parsing template": "chat_template", "VK_ERROR_OUT_OF_DEVICE_MEMORY": "insufficient_vram", "cannot allocate memory": "insufficient_ram", "Vulkan: VK_ERROR_DEVICE_LOST": "gpu_error", "permission denied": "file_access", "unexpected end of file": "invalid_model", "llama model loader exited for an unspecified reason": "unknown", "model size =8GB; GPU offload=0; chat template contains jinja": "unknown"}
	for log, want := range cases {
		code, _ := classifyLlamaStartup(log, false)
		if code != want {
			t.Fatal(log, code, want)
		}
	}
	if code, _ := classifyLlamaStartup("loading is still in progress", true); code != "startup_timeout" {
		t.Fatal(code)
	}
}
func TestRuntimeDiagnosticsRedactKeysAndRemainInsidePortableStorage(t *testing.T) {
	defer temporaryPortable(t)()
	key := "private-loopback-auth-key"
	logs := &llamaLogCapture{}
	logs.Write([]byte("--api-key " + key + "\nAuthorization: Bearer another-secret\nunknown model architecture: future"))
	f := runtimeLlamaFailure(nil, logs, key, ggufModel{Name: "fixture", Architecture: "future"}, Config{}, "cpu", false)
	if f.Code != "unsupported_architecture" || !strings.HasPrefix(f.LogFile, appDir()+string(os.PathSeparator)) {
		t.Fatal(f)
	}
	raw, e := os.ReadFile(f.LogFile)
	if e != nil {
		t.Fatal(e)
	}
	if strings.Contains(string(raw), key) || strings.Contains(string(raw), "another-secret") {
		t.Fatal("auth key written to diagnostics")
	}
	if !json.Valid(raw) {
		t.Fatal("invalid diagnostic record")
	}
	if _, e = os.Stat(filepath.Join(hostAppDir(), "logs")); !os.IsNotExist(e) {
		t.Fatal("portable diagnostic wrote host logs", e)
	}
}
func TestPinnedRuntimeCapabilitiesDoNotClaimUniversalGGUFSupport(t *testing.T) {
	for _, arch := range []string{"qwen3", "qwen3moe", "qwen35moe"} {
		if e := validateLlamaArchitecture(ggufMetadata{Architecture: arch}); e != nil {
			t.Fatal(arch, e)
		}
	}
	if e := validateLlamaArchitecture(ggufMetadata{Architecture: "future-unreviewed-architecture"}); e == nil {
		t.Fatal("unknown architecture claimed compatible")
	}
}
