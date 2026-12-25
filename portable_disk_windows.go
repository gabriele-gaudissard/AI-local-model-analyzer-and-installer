//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var storageKernel = syscall.NewLazyDLL("kernel32.dll")
var volumeInfo = storageKernel.NewProc("GetVolumeInformationW")

func nativeStorageInfo(path string) (storageInfo, error) {
	i := storageInfo{Path: path}
	p, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return i, e
	}
	var available, total, free uint64
	r, _, e := storageKernel.NewProc("GetDiskFreeSpaceExW").Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&available)), uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&free)))
	if r == 0 {
		return i, e
	}
	i.Available = available
	i.Total = total
	var root [32768]uint16
	r, _, e = storageKernel.NewProc("GetVolumePathNameW").Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&root[0])), uintptr(len(root)))
	if r == 0 {
		return i, e
	}
	var fs [64]uint16
	var flags uint32
	r, _, e = volumeInfo.Call(uintptr(unsafe.Pointer(&root[0])), 0, 0, 0, 0, uintptr(unsafe.Pointer(&flags)), uintptr(unsafe.Pointer(&fs[0])), uintptr(len(fs)))
	if r == 0 {
		return i, e
	}
	i.Filesystem = syscall.UTF16ToString(fs[:])
	i.ReadOnly = flags&0x80000 != 0
	return i, nil
}
func portableDisk(p string) (uint64, string, error) {
	i, e := inspectStorage(p)
	return i.Available, i.Filesystem, e
}
