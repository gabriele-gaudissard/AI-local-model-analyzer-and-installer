package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const portableInternal = ".local-ai"

type portableShellAsset struct {
	Path, Hash, Version string
	Size                int64
}
type portableShellManifest struct {
	Schema         int
	InstallationID string
	Platforms      map[string]portableShellAsset
}

func portableShellName() string {
	if runtime.GOOS == "windows" {
		return "Local AI Universal.exe"
	}
	return "Local AI Universal"
}
func portableRestoreName() string {
	if runtime.GOOS == "windows" {
		return "Restore Launcher.exe"
	}
	return "Restore Launcher"
}
func portableVisibleRoot(root string) string {
	if filepath.Base(root) == portableInternal {
		return filepath.Dir(root)
	}
	return root
}
func readPortableShell(root string) (portableShellManifest, error) {
	var m portableShellManifest
	raw, e := os.ReadFile(filepath.Join(root, "layout.json"))
	if e != nil {
		return m, fmt.Errorf("Portable launcher metadata is missing: %w", e)
	}
	if len(raw) > 65536 || json.Unmarshal(raw, &m) != nil || m.Schema != 1 || m.Platforms == nil || (!conversationID.MatchString(m.InstallationID) && m.InstallationID != "template") {
		return m, fmt.Errorf("Portable launcher metadata is invalid")
	}
	return m, nil
}
func shellPayload(root string, m portableShellManifest) (string, portableShellAsset, error) {
	a, ok := m.Platforms[platformKey()]
	if !ok {
		return "", a, fmt.Errorf("Portable components for this platform are unavailable")
	}
	want := filepath.ToSlash(filepath.Join("launchers", platformKey(), filepath.Base(portableExecutable(root))))
	if a.Path != want || !hashPattern.MatchString(a.Hash) || a.Size < 1 || a.Size > maxUpdateSize {
		return "", a, fmt.Errorf("Portable launcher metadata is invalid")
	}
	p := filepath.Join(root, filepath.FromSlash(a.Path))
	st, e := os.Lstat(p)
	if e != nil || !st.Mode().IsRegular() || st.Size() != a.Size {
		return "", a, fmt.Errorf("Portable launcher payload is missing or damaged")
	}
	if h, e := fileDigest(p); e != nil || h != a.Hash || !isAppBinary(p) {
		return "", a, fmt.Errorf("Portable launcher payload is missing or damaged")
	}
	return p, a, nil
}
func writePortableShell(root, identity string, versions ...string) error {
	if filepath.Base(root) != portableInternal {
		return nil
	}
	payload := portableExecutable(root)
	hash, e := fileDigest(payload)
	if e != nil {
		return e
	}
	st, e := os.Stat(payload)
	if e != nil {
		return e
	}
	m := portableShellManifest{Schema: 1, InstallationID: identity, Platforms: map[string]portableShellAsset{}}
	if prior, e := readPortableShell(root); e == nil {
		if prior.InstallationID != identity && prior.InstallationID != "template" {
			return fmt.Errorf("Portable launcher metadata is invalid")
		}
		m.Platforms = prior.Platforms
	}
	oldHash := m.Platforms[platformKey()].Hash
	version := appVersion
	if len(versions) > 0 {
		version = versions[0]
	}
	m.Platforms[platformKey()] = portableShellAsset{filepath.ToSlash(filepath.Join("launchers", platformKey(), filepath.Base(payload))), hash, version, st.Size()}
	targets := []string{filepath.Join(portableVisibleRoot(root), portableShellName()), filepath.Join(root, portableRestoreName())}
	for _, dst := range targets {
		if existing, e := fileDigest(dst); e == nil {
			if existing != hash && existing != oldHash {
				return fmt.Errorf("An unrecognized launcher already exists; preserve it before restoring")
			}
		} else if !os.IsNotExist(e) {
			return e
		}
	}
	for _, dst := range targets {
		if existing, e := fileDigest(dst); e == nil && existing == hash {
			continue
		}
		if e = copyVerified(context.Background(), payload, dst, func(int64) {}); e != nil {
			return e
		}
	}
	raw, _ := json.MarshalIndent(m, "", "  ")
	if e = atomicWrite(filepath.Join(root, "layout.json"), raw); e != nil {
		return e
	}
	return hidePortableDirectory(root)
}
func restorePortableLauncher(root string, replace bool) (bool, error) {
	m, e := readPortableShell(root)
	if e != nil {
		return false, e
	}
	payload, a, e := shellPayload(root, m)
	if e != nil {
		return false, e
	}
	raw, e := os.ReadFile(filepath.Join(root, portableMarker))
	var marker portableManifest
	if e != nil || json.Unmarshal(raw, &marker) != nil || marker.Schema != 1 || marker.ID != m.InstallationID {
		return false, fmt.Errorf("Portable launcher metadata is invalid")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	lock, e := lockStorage(ctx, filepath.Join(root, "shell.lock"))
	if e != nil {
		return false, e
	}
	defer lock.Close()
	target := filepath.Join(portableVisibleRoot(root), portableShellName())
	if hash, e := fileDigest(target); e == nil {
		if hash == a.Hash {
			return false, nil
		}
		if !replace {
			return false, fmt.Errorf("An unrecognized launcher already exists; preserve it before restoring")
		}
		backup := filepath.Join(root, "backups", "launchers", fmt.Sprint(time.Now().UnixNano())+".backup")
		if e = copyVerified(ctx, target, backup, func(int64) {}); e != nil {
			return false, e
		}
	} else if !os.IsNotExist(e) {
		return false, e
	}
	if e = copyVerified(ctx, payload, target, func(int64) {}); e != nil {
		return false, e
	}
	if hash, e := fileDigest(target); e != nil || hash != a.Hash {
		return false, fmt.Errorf("Copy verification failed")
	}
	return true, nil
}
func handlePortableShell() bool {
	exe, e := os.Executable()
	if e != nil {
		return false
	}
	dir := filepath.Dir(exe)
	restore := strings.EqualFold(filepath.Base(exe), portableRestoreName()) || contains(os.Args, "--restore-launcher")
	root := filepath.Join(dir, portableInternal)
	if restore {
		root = dir
		if filepath.Base(root) != portableInternal {
			if found, _, err := findPortableRoot(exe); err == nil {
				root = found
			}
		}
	}
	_, layoutErr := os.Stat(filepath.Join(root, "layout.json"))
	visible := strings.EqualFold(filepath.Base(exe), portableShellName())
	if !restore && layoutErr != nil && !visible {
		return false
	}
	if restore || visible || layoutErr == nil {
		if raw, e := os.ReadFile(filepath.Join(root, portableMarker)); e == nil {
			var marker portableManifest
			if json.Unmarshal(raw, &marker) == nil && conversationID.MatchString(marker.ID) {
				portableRoot = root
				portableIdentity = marker.ID
				if _, e := os.Stat(filepath.Join(root, "updates", "active.json")); e == nil && handlePortableUpdate() {
					shellMessage(translateUI("Portable update is in progress"), false)
					return true
				}
			}
		}

		if b, e := os.ReadFile(filepath.Join(root, "data", "language.txt")); e == nil {
			if i := languageIndex(strings.TrimSpace(string(b))); i >= 0 {
				currentLanguage.Store(int32(i))
			}
		}
		if restore {
			changed, e := restorePortableLauncher(root, contains(os.Args, "--replace"))
			if e != nil {
				shellMessage(localizedError(e.Error())+"\n"+e.Error(), true)
			} else if changed {
				shellMessage(translateUI("Launcher restored and verified"), false)
			} else {
				shellMessage(translateUI("The launcher is already valid"), false)
			}
			return true
		}
		m, e := readPortableShell(root)
		if e == nil {
			var payload string
			payload, _, e = shellPayload(root, m)
			if e == nil {
				args := os.Args[1:]
				if len(args) == 0 {
					args = []string{"--chat"}
				}
				cmd := exec.Command(payload, args...)
				configureUpdateProcess(cmd)
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr
				if e = cmd.Start(); e == nil {
					_ = cmd.Process.Release()
					return true
				}
			}
		}
		shellMessage(localizedError(e.Error())+"\n"+e.Error(), true)
		return true
	}
	return false
}
