//go:build linux

package main
import("syscall")
func portableDisk(p string)(uint64,string,error){var s syscall.Statfs_t;e:=syscall.Statfs(p,&s);return uint64(s.Bavail)*uint64(s.Bsize),map[int64]string{0x4d44:"FAT32",0x2011bab0:"exFAT",0xef53:"ext4",0x5346544e:"NTFS",0x9123683e:"Btrfs",0x794c7630:"overlay"}[int64(s.Type)],e}
