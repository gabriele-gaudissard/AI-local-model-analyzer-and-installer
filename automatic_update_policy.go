package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// Installation-scoped policy shared by Analyzer and Chat. Callers must pass the
// actual data root; portable callers never substitute a host-local directory.
type automaticUpdatePolicy struct {
	Schema          int
	Enabled         bool
	Download        bool
	Apply           string
	IntervalMinutes int
	Channel         string
}

func defaultAutomaticUpdatePolicy() automaticUpdatePolicy {
	return automaticUpdatePolicy{1, true, true, "restart", 240, "stable"}
}
func validAutomaticUpdatePolicy(p automaticUpdatePolicy) bool {
	return p.Schema == 1 && p.Channel == "stable" && (p.Apply == "restart" || p.Apply == "idle") && p.IntervalMinutes >= 15 && p.IntervalMinutes <= 1440
}
func readUpdatePolicyBytes(path string) ([]byte, error) {
	st, e := os.Lstat(path)
	if e != nil {
		return nil, e
	}
	if !st.Mode().IsRegular() || st.Size() > 4096 {
		return nil, fmt.Errorf("Invalid update policy file")
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 4097))
	if e != nil {
		return nil, e
	}
	if len(b) > 4096 {
		return nil, fmt.Errorf("Update policy exceeds limit")
	}
	return b, nil
}
func readAutomaticUpdatePolicy(root string) (automaticUpdatePolicy, error) {
	var p automaticUpdatePolicy
	if root == "" || !filepath.IsAbs(root) {
		return p, fmt.Errorf("Invalid update policy destination")
	}
	b, e := readUpdatePolicyBytes(filepath.Join(root, "automatic-updates.json"))
	if os.IsNotExist(e) {
		return defaultAutomaticUpdatePolicy(), nil
	}
	if e != nil {
		return p, e
	}
	if len(b) > 4096 || json.Unmarshal(b, &p) != nil || !validAutomaticUpdatePolicy(p) {
		return p, fmt.Errorf("Unsupported or corrupt automatic update policy; preserve the file for recovery")
	}
	return p, nil
}
func saveAutomaticUpdatePolicy(root string, p automaticUpdatePolicy) error {
	if root == "" || !filepath.IsAbs(root) || !validAutomaticUpdatePolicy(p) {
		return fmt.Errorf("Invalid automatic update policy")
	}
	path := filepath.Join(root, "automatic-updates.json")
	st, e := os.Lstat(root)
	if e != nil {
		return e
	}
	if !st.IsDir() {
		return fmt.Errorf("Update policy storage is unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	gate, e := lockStorage(ctx, filepath.Join(root, "automatic-update-policy.lock"))
	if e != nil {
		return e
	}
	defer gate.Close()
	if b, e := readUpdatePolicyBytes(path); e == nil {
		var old automaticUpdatePolicy
		if json.Unmarshal(b, &old) != nil || !validAutomaticUpdatePolicy(old) {
			return fmt.Errorf("Preserve unsupported update policy before migration")
		}
		if e = atomicWrite(path+".previous", b); e != nil {
			return e
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	b, e := json.Marshal(p)
	if e != nil {
		return e
	}
	return atomicWrite(path, b)
}
