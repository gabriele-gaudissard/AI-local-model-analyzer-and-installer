//go:build linux

package main

import "syscall"

func nativeStorageInfo(p string) (storageInfo, error) {
	var s syscall.Statfs_t
	e := syscall.Statfs(p, &s)
	i := storageInfo{Path: p, Available: uint64(s.Bavail) * uint64(s.Bsize), Total: uint64(s.Blocks) * uint64(s.Bsize), ReadOnly: s.Flags&1 != 0}
	i.Filesystem = map[int64]string{0x4d44: "FAT32", 0x2011bab0: "exFAT", 0xef53: "ext4", 0x5346544e: "NTFS", 0x7366746e: "NTFS", 0x9123683e: "Btrfs", 0x58465342: "XFS", 0x2fc12fc1: "ZFS", 0xf2f52010: "F2FS", 0x01021994: "tmpfs", 0x794c7630: "overlay"}[int64(s.Type)]
	return i, e
}
func portableDisk(p string) (uint64, string, error) {
	i, e := inspectStorage(p)
	return i.Available, i.Filesystem, e
}
