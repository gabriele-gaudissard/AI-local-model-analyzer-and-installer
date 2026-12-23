//go:build !windows

package main

func focusNativeInstance(pid int) bool { return false }
