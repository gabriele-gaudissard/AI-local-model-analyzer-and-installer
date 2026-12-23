package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
)

type shellSnapshot struct {
	Kind, Hash string
	Exists     bool
}

func shellFile(root, kind string) string {
	switch kind {
	case "layout":
		return filepath.Join(root, "layout.json")
	case "restore":
		return filepath.Join(root, portableRestoreName())
	case "visible":
		return filepath.Join(portableVisibleRoot(root), portableShellName())
	}
	return ""
}
func snapshotPortableShell(ctx context.Context, s *portableUpdateState) error {
	if filepath.Base(portableRoot) != portableInternal {
		return nil
	}
	s.Shell = nil
	for _, kind := range []string{"layout", "restore", "visible"} {
		p := shellFile(portableRoot, kind)
		item := shellSnapshot{Kind: kind}
		h, e := fileDigest(p)
		if e == nil {
			item.Exists = true
			item.Hash = h
			if e = copyVerified(ctx, p, filepath.Join(portableUpdateDir(s.ID), "shell-snapshot", kind), func(int64) {}); e != nil {
				return e
			}
		} else if !os.IsNotExist(e) {
			return e
		}
		s.Shell = append(s.Shell, item)
	}
	return nil
}
func restorePortableShellSnapshot(ctx context.Context, s portableUpdateState) error {
	for _, item := range s.Shell {
		p := shellFile(portableRoot, item.Kind)
		if p == "" {
			return fmt.Errorf("Invalid portable update state")
		}
		// Preserve external replacements rather than overwriting unknown files.
		current, e := fileDigest(p)
		if e != nil && !os.IsNotExist(e) {
			return e
		}
		if e == nil && current != item.Hash {
			if item.Kind == "layout" {
				currentLayout, e := readPortableShell(portableRoot)
				if e != nil {
					return e
				}
				var prior portableShellManifest
				raw, e := os.ReadFile(filepath.Join(portableUpdateDir(s.ID), "shell-snapshot", item.Kind))
				if e != nil || json.Unmarshal(raw, &prior) != nil {
					return fmt.Errorf("Portable launcher snapshot is corrupt")
				}
				active := currentLayout.Platforms[platformKey()]
				if active.Hash != s.NewHash || currentLayout.InstallationID != prior.InstallationID {
					return fmt.Errorf("Update target changed unexpectedly")
				}
				prior.Platforms[platformKey()] = active
				if !reflect.DeepEqual(prior, currentLayout) {
					return fmt.Errorf("Update target changed unexpectedly")
				}
			} else if current != s.NewHash {
				return fmt.Errorf("Update target changed unexpectedly")
			}
		}
		if item.Exists {
			source := filepath.Join(portableUpdateDir(s.ID), "shell-snapshot", item.Kind)
			if h, e := fileDigest(source); e != nil || h != item.Hash {
				return fmt.Errorf("Portable launcher snapshot is corrupt")
			}
		}
	}
	for _, item := range s.Shell {
		p := shellFile(portableRoot, item.Kind)
		if item.Exists {
			if e := copyVerified(ctx, filepath.Join(portableUpdateDir(s.ID), "shell-snapshot", item.Kind), p, func(int64) {}); e != nil {
				return e
			}
		} else {
			if e := os.Remove(p); e != nil && !os.IsNotExist(e) {
				return e
			}
		}
	}
	return nil
}
