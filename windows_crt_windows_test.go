package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

type offlineCRTTransport struct{}

func (offlineCRTTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, fmt.Errorf("Network disabled by CRT recovery test")
}

// Real Microsoft download/signature/CAB tests run explicitly on native Windows.
func TestWindowsCRTProvisionAndRecovery(t *testing.T) {
	if os.Getenv("LOCALAI_TEST_WINDOWS_CRT") != "1" {
		t.Skip("Explicit real Microsoft runtime test")
	}
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "portable space-é 日本語")
	dir := filepath.Join(root, "runtime")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := prepareWindowsCRT(ctx, root, dir, func(int64, int64) {}); err != nil {
		t.Fatal(err)
	}
	if !windowsCRTReady(ctx, dir) {
		t.Fatal("Provisioned runtime not verified")
	}
	paths := []string{}
	for _, f := range pinnedWindowsCRT().Files {
		paths = append(paths, filepath.Join(dir, f.Name))
	}
	if err := verifyMicrosoftSignatures(ctx, paths); err != nil {
		t.Fatal(err)
	}
	previous := http.DefaultTransport
	http.DefaultTransport = offlineCRTTransport{}
	defer func() { http.DefaultTransport = previous }()
	// Simulate interrupted deployment and corruption. The verified original
	// download repairs both while HTTP is explicitly disabled.
	for i, f := range pinnedWindowsCRT().Files {
		p := filepath.Join(dir, f.Name)
		if i%2 == 0 {
			if err := os.Remove(p); err != nil {
				t.Fatal(err)
			}
		} else {
			if err := os.WriteFile(p, []byte("damaged"), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := prepareWindowsCRT(ctx, root, dir, func(int64, int64) {}); err != nil {
		t.Fatal(err)
	}
	if !windowsCRTReady(ctx, dir) {
		t.Fatal("Offline cached recovery failed")
	}
	// A valid complete runtime needs neither cache nor network.
	if err := os.RemoveAll(filepath.Join(root, "cache")); err != nil {
		t.Fatal(err)
	}
	if err := prepareWindowsCRT(ctx, root, dir, func(int64, int64) {}); err != nil {
		t.Fatal(err)
	}
	first := pinnedWindowsCRT().Files[0]
	if err := os.Remove(filepath.Join(dir, first.Name)); err != nil {
		t.Fatal(err)
	}
	if err := prepareWindowsCRT(ctx, root, dir, func(int64, int64) {}); err == nil {
		t.Fatal("Missing offline component reported as success")
	}
	for _, f := range pinnedWindowsCRT().Files[1:] {
		if _, err := os.Stat(filepath.Join(dir, f.Name)); err != nil {
			t.Fatal("Failed repair removed an existing DLL", err)
		}
	}
	// The extraction helper's app-controlled data must remain in the portable
	// environment; actual package tests independently monitor isolated host dirs.
	if entries, err := os.ReadDir(filepath.Join(root, "temp")); err != nil || len(entries) != 0 {
		t.Fatal("Extraction staging was not released", err)
	}
	t.Log("Real Microsoft x64 signature verification, nonexecuting CAB extraction, Unicode paths, interrupted/corrupt offline recovery and missing-component failure passed")
}
