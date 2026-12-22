//go:build darwin || linux

package main
import("syscall")
func portableDisk(p string)(uint64,string,error){var s syscall.Statfs_t;e:=syscall.Statfs(p,&s);return uint64(s.Bavail)*uint64(s.Bsize),"unknown",e}
