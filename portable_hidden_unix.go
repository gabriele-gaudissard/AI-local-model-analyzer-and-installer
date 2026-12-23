//go:build !windows

package main

import (
	"fmt"
	"os"
)

func hidePortableDirectory(path string) error { return nil } // dot directory convention
func shellMessage(message string, failure bool) {
	if failure {
		fmt.Fprintln(os.Stderr, message)
	} else {
		fmt.Println(message)
	}
}
