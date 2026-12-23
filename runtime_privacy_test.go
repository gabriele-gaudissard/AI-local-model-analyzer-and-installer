package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func envMap(values []string) map[string]string {
	out := map[string]string{}
	for _, line := range values {
		k, v, _ := strings.Cut(line, "=")
		out[strings.ToUpper(k)] = v
	}
	return out
}
func TestPortableOwnedRuntimeOverridesHostCachePaths(t *testing.T) {
	defer temporaryPortable(t)()
	for _, key := range []string{"CUDA_CACHE_PATH", "MESA_SHADER_CACHE_DIR", "XDG_STATE_HOME", "OLLAMA_KV_CACHE_DIR", "OLLAMA_MODELS", "OLLAMA_HOST"} {
		t.Setenv(key, filepath.Join(t.TempDir(), "host-path"))
	}
	env := envMap(ownedRuntimeEnv("127.0.0.1:12345"))
	for _, key := range []string{"CUDA_CACHE_PATH", "MESA_SHADER_CACHE_DIR", "XDG_STATE_HOME", "OLLAMA_KV_CACHE_DIR", "OLLAMA_MODELS", "HOME", "USERPROFILE", "LOCALAPPDATA", "APPDATA", "TEMP", "TMP", "TMPDIR", "XDG_CACHE_HOME", "XDG_CONFIG_HOME", "XDG_DATA_HOME"} {
		rel, e := filepath.Rel(portableRoot, env[key])
		if e != nil || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			t.Fatal(key, env[key], e)
		}
	}
	if env["OLLAMA_HOST"] != "127.0.0.1:12345" || env["OLLAMA_KV_CACHE_DISK_SIZE"] != "0" || env["OLLAMA_DEBUG_LOG_REQUESTS"] != "0" || env["OLLAMA_NOHISTORY"] != "1" {
		t.Fatal("owned runtime privacy overrides missing")
	}
	envValues, e := portableSubprocessEnv(nil)
	if e != nil {
		t.Fatal(e)
	}
	env = envMap(envValues)
	for _, key := range []string{"XDG_STATE_HOME", "CUDA_CACHE_PATH", "MESA_SHADER_CACHE_DIR"} {
		if !strings.HasPrefix(env[key], portableRoot+string(filepath.Separator)) {
			t.Fatal("helper escaped portable storage", key, env[key])
		}
	}
}

func TestBootstrapKeepsWorkingDataAndHelpersBesideLauncher(t *testing.T) {
	oldRoot, oldID := bootstrapRoot, bootstrapIdentity
	defer func() { bootstrapRoot = oldRoot; bootstrapIdentity = oldID }()
	bootstrapRoot = filepath.Join(t.TempDir(), "bootstrap-data")
	if e := initializeBootstrapStorage(); e != nil {
		t.Fatal(e)
	}
	if e := verifyPortablePresence(); e != nil {
		t.Fatal(e)
	}
	if appDir() != bootstrapRoot {
		t.Fatal("bootstrap working data escaped", appDir())
	}
	if engineURL() == baseURL {
		t.Fatal("bootstrap reused host Ollama endpoint")
	}
	values, e := portableSubprocessEnv(nil)
	if e != nil {
		t.Fatal(e)
	}
	env := envMap(values)
	for _, key := range []string{"HOME", "USERPROFILE", "LOCALAPPDATA", "APPDATA", "TEMP", "TMPDIR", "CUDA_CACHE_PATH", "MESA_SHADER_CACHE_DIR", "XDG_STATE_HOME"} {
		if !strings.HasPrefix(env[key], bootstrapRoot+string(filepath.Separator)) {
			t.Fatal(key, "escaped bootstrap working storage")
		}
	}
	if e = os.RemoveAll(bootstrapRoot); e != nil {
		t.Fatal(e)
	}
	if e = verifyPortablePresence(); e == nil {
		t.Fatal("disconnected bootstrap storage accepted")
	}
}
