//go:build darwin

package main

import (
	"strings"
	"syscall"
)

func nativeStorageInfo(p string) (storageInfo, error) {
	var s syscall.Statfs_t
	e := syscall.Statfs(p, &s)
	name := make([]byte, len(s.Fstypename))
	for i, v := range s.Fstypename {
		name[i] = byte(v)
	}
	return storageInfo{Path: p, Available: uint64(s.Bavail) * uint64(s.Bsize), Total: uint64(s.Blocks) * uint64(s.Bsize), Filesystem: strings.TrimRight(string(name), "\x00"), ReadOnly: s.Flags&1 != 0}, e
}
func portableDisk(p string) (uint64, string, error) {
	i, e := inspectStorage(p)
	return i.Available, i.Filesystem, e
}
