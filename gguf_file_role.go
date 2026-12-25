package main

import (
	"path/filepath"
	"strings"
)

// Repository names may legitimately contain MTP. Only standalone component
// filenames are excluded here; architecture/contents need separate inspection.
func auxiliaryGGUFFile(path string) bool {
	name := strings.ToLower(filepath.Base(filepath.FromSlash(path)))
	if strings.Contains(name, "mmproj") {
		return true
	}
	for _, prefix := range []string{"mmproj-", "mmproj_", "mmproj.", "mtp-", "mtp_", "mtp.", "projector-", "projector_"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}
