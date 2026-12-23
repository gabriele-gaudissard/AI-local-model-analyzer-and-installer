//go:build windows

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

// Native and browser Analyzer share the same storage/role file lock. A second
// launch focuses the native window or reopens the authenticated web session.
func nativeAnalyzerInstance() (func(), bool) {
	lock, path, e := claimInstance(false)
	if e != nil {
		dialog(localizedError(e.Error()), 0x30)
		return func() {}, false
	}
	if lock == nil {
		return func() {}, false
	}
	raw, _ := json.Marshal(instanceInfo{NativePID: os.Getpid()})
	if e = atomicWrite(path, raw); e != nil {
		lock.Close()
		dialog(localizedError(e.Error()), 0x30)
		return func() {}, false
	}
	return func() { _ = os.Remove(path); lock.Close() }, true
}
func focusNativeInstance(pid int) bool {
	found := false
	enum := user32.NewProc("EnumWindows")
	owner := user32.NewProc("GetWindowThreadProcessId")
	class := user32.NewProc("GetClassNameW")
	foreground := user32.NewProc("SetForegroundWindow")
	callback := syscall.NewCallback(func(h, l uintptr) uintptr {
		var actual uint32
		owner.Call(h, uintptr(unsafe.Pointer(&actual)))
		if int(actual) != pid {
			return 1
		}
		var name [64]uint16
		class.Call(h, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)))
		if syscall.UTF16ToString(name[:]) != "LocalAIWindowsClass" {
			return 1
		}
		show.Call(h, 9)
		foreground.Call(h)
		found = true
		return 0
	})
	enum.Call(callback, 0)
	return found
}
func handoffNativeAdvisor(args ...string) error {
	mu.Lock()
	busy := work.busy
	mu.Unlock()
	if busy {
		return fmt.Errorf("Another operation is running.")
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	arguments := append([]string{"--web-advisor", "--native-handoff"}, args...)
	if contains(os.Args, "--no-browser") {
		arguments = append(arguments, "--no-browser")
	}
	child := hidden(exe, arguments...)
	if e = child.Start(); e != nil {
		return e
	}
	_ = child.Process.Release()
	// The child waits on the shared role lock. Native cleanup releases it after
	// this window closes; no parallel Analyzer server is left behind.
	destroy.Call(window)
	return nil
}
