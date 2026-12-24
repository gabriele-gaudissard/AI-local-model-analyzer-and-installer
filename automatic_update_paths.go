package main

import "path/filepath"

// Preferences remain installation-wide; prepared binaries and scheduling are
// platform-specific so moving a portable drive cannot hide another OS's update.
func automaticUpdatePlatformDir(root string) string {
	return filepath.Join(root, "automatic-updates", platformKey())
}
func automaticUpdateIndexPath(root string) string {
	return filepath.Join(automaticUpdatePlatformDir(root), "current.json")
}
func automaticUpdateStatusPath(root string) string {
	return filepath.Join(automaticUpdatePlatformDir(root), "check.json")
}
