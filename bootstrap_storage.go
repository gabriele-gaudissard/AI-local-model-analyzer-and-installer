package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var bootstrapIdentity string

func isolatedStorageRoot() string {
	if isPortable() {
		return portableRoot
	}
	return bootstrapRoot
}
func initializeBootstrapStorage() error {
	if bootstrapRoot == "" {
		return nil
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	if _, e = os.Stat(exe); e != nil {
		return e
	}
	path := filepath.Join(bootstrapRoot, "bootstrap-id.txt")
	raw, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		if e = os.MkdirAll(bootstrapRoot, 0700); e != nil {
			return e
		}
		id, e := newConversationID()
		if e != nil {
			return e
		}
		if e = atomicWrite(path, []byte(id)); e != nil {
			return e
		}
		raw = []byte(id)
	} else if e != nil {
		return e
	}
	id := strings.TrimSpace(string(raw))
	if !conversationID.MatchString(id) {
		return fmt.Errorf("Invalid portable installation")
	}
	bootstrapIdentity = id
	return nil
}
func verifyBootstrapPresence() error {
	raw, e := os.ReadFile(filepath.Join(bootstrapRoot, "bootstrap-id.txt"))
	if e != nil || strings.TrimSpace(string(raw)) != bootstrapIdentity || bootstrapIdentity == "" {
		return fmt.Errorf("Portable storage is unavailable")
	}
	return nil
}
