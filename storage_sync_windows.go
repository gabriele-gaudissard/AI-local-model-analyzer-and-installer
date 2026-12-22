//go:build windows
package main
// File contents are flushed before atomic replacement. Directory persistence is
// managed by Windows/the filesystem; sudden removal is never claimed lossless.
func syncStorageDirectory(path string)error{return nil}
