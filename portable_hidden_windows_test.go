//go:build windows

package main

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"unsafe"
)

func TestPortableDirectoryHasWindowsHiddenAttribute(t *testing.T) {
	p := filepath.Join(t.TempDir(), portableInternal)
	if e := os.Mkdir(p, 0700); e != nil {
		t.Fatal(e)
	}
	if e := hidePortableDirectory(p); e != nil {
		t.Fatal(e)
	}
	name, _ := syscall.UTF16PtrFromString(p)
	flags, _, e := kernelJob.NewProc("GetFileAttributesW").Call(uintptr(unsafe.Pointer(name)))
	if uint32(flags) == 0xffffffff || flags&2 == 0 {
		t.Fatal("directory is not hidden on Windows", flags, e)
	}
}
