package main

import (
	"context"
	"fmt"
	"os"
)

func createUpdateMarker(ctx context.Context, path, value string) error {
	if value == "" || len(value) > 128 {
		return fmt.Errorf("Invalid update ownership marker")
	}
	gate, e := lockStorage(ctx, path+".lock")
	if e != nil {
		return e
	}
	defer gate.Close()
	if _, e = os.Lstat(path); e == nil {
		return fmt.Errorf("An update needs recovery before another update")
	} else if !os.IsNotExist(e) {
		return e
	}
	return atomicWrite(path, []byte(value))
}
func clearUpdateMarker(ctx context.Context, path, expected string) error {
	gate, e := lockStorage(ctx, path+".lock")
	if e != nil {
		return e
	}
	defer gate.Close()
	b, e := readUpdatePolicyBytes(path)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	if string(b) != expected {
		return fmt.Errorf("Another update owns the recovery marker")
	}
	return os.Remove(path)
}
