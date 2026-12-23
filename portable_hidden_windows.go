//go:build windows

package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

func hidePortableDirectory(path string) error {
	p, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return e
	}
	get := kernelJob.NewProc("GetFileAttributesW")
	set := kernelJob.NewProc("SetFileAttributesW")
	flags, _, err := get.Call(uintptr(unsafe.Pointer(p)))
	if uint32(flags) == 0xffffffff {
		return err
	}
	r, _, err := set.Call(uintptr(unsafe.Pointer(p)), flags|2)
	if r == 0 {
		return err
	}
	return nil
}
func shellMessage(message string, failure bool) {
	kind := uintptr(0x40)
	if failure {
		kind = 0x10
	}
	if contains(os.Args, "--no-browser") {
		fmt.Fprintln(os.Stdout, message)
		return
	}
	dialog(message, kind)
}
