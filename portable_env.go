package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const portableMarker = "localai-portable.json"

type portableManifest struct {
	Schema int
	ID     string
}

var portableRoot string
var portableIdentity string

func platformKey() string { return runtime.GOOS + "-" + runtime.GOARCH }
func findPortableRoot(executable string) (string, portableManifest, error) {
	root := filepath.Dir(executable)
	for i := 0; i < 4; i++ {
		raw, e := os.ReadFile(filepath.Join(root, portableMarker))
		if e == nil {
			var m portableManifest
			if json.Unmarshal(raw, &m) != nil || m.Schema != 1 || (!conversationID.MatchString(m.ID) && m.ID != "template") {
				return "", m, fmt.Errorf("Invalid portable installation")
			}
			return root, m, nil
		}
		if !os.IsNotExist(e) {
			return "", portableManifest{}, e
		}
		parent := filepath.Dir(root)
		if parent == root {
			break
		}
		root = parent
	}
	return "", portableManifest{}, nil
}
func initPortable() error {
	if bootstrapRoot != "" {
		return initializeBootstrapStorage()
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	if e := checkLayoutMigration(exe); e != nil {
		return e
	}
	root, m, e := findPortableRoot(exe)
	if e != nil {
		return e
	}
	if root == "" && strings.HasPrefix(strings.ToLower(filepath.Base(exe)), "localai-portable") {
		return fmt.Errorf("Portable storage marker is missing; restore the installation marker before launching")
	}
	portableRoot = root
	portableIdentity = m.ID
	if m.ID == "template" {
		language, e := confirmPortablePackage()
		if e != nil {
			return e
		}
		id, e := newConversationID()
		if e != nil {
			return e
		}
		raw, _ := json.Marshal(portableManifest{1, id})
		if e = atomicWrite(filepath.Join(root, portableMarker), raw); e != nil {
			return e
		}
		portableIdentity = id
		if e = writePortableShell(root, id); e != nil {
			return e
		}
		if e = atomicWrite(filepath.Join(root, "data", "language.txt"), []byte(language)); e != nil {
			return e
		}
	}
	return nil
}
func isPortable() bool { return portableRoot != "" }
func verifyPortablePresence() error {
	if !isPortable() {
		if bootstrapRoot != "" {
			return verifyBootstrapPresence()
		}
		return nil
	}
	if portableInstalling {
		return nil
	}
	raw, e := os.ReadFile(filepath.Join(portableRoot, portableMarker))
	if e != nil {
		return fmt.Errorf("Portable storage is unavailable: %w", e)
	}
	var m portableManifest
	if json.Unmarshal(raw, &m) != nil || m.Schema != 1 || m.ID != portableIdentity {
		return fmt.Errorf("Portable storage is unavailable")
	}
	return nil
}
func portableExecutable(root string) string {
	n := "LocalAI-Portable"
	if runtime.GOOS == "windows" {
		n += ".exe"
	}
	return filepath.Join(root, "launchers", platformKey(), n)
}
func portableModels() string { return filepath.Join(portableRoot, "models") }
func bundledOllama() string {
	dir := filepath.Join(portableRoot, "runtime", "ollama", platformKey())
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(dir, "ollama.exe")
	case "linux":
		return filepath.Join(dir, "bin", "ollama")
	default:
		return filepath.Join(dir, "ollama")
	}
}
func childEnv(overrides map[string]string) []string {
	out := []string{}
	for _, v := range os.Environ() {
		key, _, _ := strings.Cut(v, "=")
		skip := false
		for k := range overrides {
			if strings.EqualFold(k, key) {
				skip = true
				break
			}
		}
		if strings.HasPrefix(strings.ToUpper(key), "OLLAMA_") {
			skip = true
		}
		if !skip {
			out = append(out, v)
		}
	}
	for k, v := range overrides {
		out = append(out, k+"="+v)
	}
	return out
}
