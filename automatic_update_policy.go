package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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
func readAutomaticUpdatePolicy(root string) (automaticUpdatePolicy, error) {
	var p automaticUpdatePolicy
	if root == "" || !filepath.IsAbs(root) {
		return p, fmt.Errorf("Invalid update policy destination")
	}
	b, e := os.ReadFile(filepath.Join(root, "automatic-updates.json"))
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
	if b, e := os.ReadFile(path); e == nil {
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
