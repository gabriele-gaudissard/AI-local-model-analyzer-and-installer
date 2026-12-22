//go:build darwin
package main
import("syscall";"strings")
func portableDisk(p string)(uint64,string,error){var s syscall.Statfs_t;e:=syscall.Statfs(p,&s);name:=make([]byte,len(s.Fstypename));for i,v:=range s.Fstypename{name[i]=byte(v)};fs:=strings.TrimRight(string(name),"\x00");if fs=="msdos"{fs="FAT32"};return uint64(s.Bavail)*uint64(s.Bsize),fs,e}
