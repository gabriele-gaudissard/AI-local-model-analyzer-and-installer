package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestVerifiedDownloadResume(t *testing.T) {
	data := []byte("verified-download-content")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") != "bytes=8-" {
			t.Error("resume range", r.Header.Get("Range"))
		}
		w.Header().Set("Content-Range", fmt.Sprintf("bytes 8-%d/%d", len(data)-1, len(data)))
		w.WriteHeader(206)
		_, _ = w.Write(data[8:])
	}))
	defer srv.Close()
	path := filepath.Join(t.TempDir(), "runtime")
	if e := os.WriteFile(path+".partial", data[:8], 0600); e != nil {
		t.Fatal(e)
	}
	if e := downloadVerified(context.Background(), srv.URL, path, digest(data), int64(len(data)), func(int64, int64) {}); e != nil {
		t.Fatal(e)
	}
	if b, e := os.ReadFile(path); e != nil || string(b) != string(data) {
		t.Fatal(string(b), e)
	}
}
func TestDownloadInterruptionKeepsResumablePartial(t *testing.T) {
	data := []byte("interrupted-download-and-recovery")
	attempt := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempt++
		if attempt == 1 {
			w.Header().Set("Content-Length", fmt.Sprint(len(data)))
			w.WriteHeader(200)
			_, _ = w.Write(data[:8])
			return
		}
		if r.Header.Get("Range") != "bytes=8-" {
			t.Error("wrong resume", r.Header.Get("Range"))
		}
		w.Header().Set("Content-Range", fmt.Sprintf("bytes 8-%d/%d", len(data)-1, len(data)))
		w.WriteHeader(206)
		_, _ = w.Write(data[8:])
	}))
	defer srv.Close()
	path := filepath.Join(t.TempDir(), "update")
	if e := downloadVerifiedOnce(context.Background(), srv.URL, path, digest(data), int64(len(data)), func(int64, int64) {}); e == nil {
		t.Fatal("interruption not reported")
	}
	if st, e := os.Stat(path + ".partial"); e != nil || st.Size() != 8 {
		t.Fatal("partial lost", e)
	}
	if e := downloadVerified(context.Background(), srv.URL, path, digest(data), int64(len(data)), func(int64, int64) {}); e != nil {
		t.Fatal(e)
	}
}

func TestVerifiedDownloadTransientRetryAndPermanentFailure(t *testing.T) {
	data := []byte("verified automatic recovery")
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(504)
			return
		}
		w.Write(data)
	}))
	defer server.Close()
	if e := downloadVerified(context.Background(), server.URL, filepath.Join(t.TempDir(), "runtime"), digest(data), int64(len(data)), func(int64, int64) {}); e != nil || calls.Load() != 2 {
		t.Fatal("transient recovery failed", e, calls.Load())
	}
	calls.Store(0)
	permanent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); w.WriteHeader(403) }))
	defer permanent.Close()
	if e := downloadVerified(context.Background(), permanent.URL, filepath.Join(t.TempDir(), "runtime"), digest(data), int64(len(data)), func(int64, int64) {}); e == nil || calls.Load() != 1 {
		t.Fatal("permanent failure retried", e, calls.Load())
	}
}
func TestVerifiedDownloadCanceledBackoff(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { cancel(); w.WriteHeader(504) }))
	defer server.Close()
	if e := downloadVerified(ctx, server.URL, filepath.Join(t.TempDir(), "runtime"), strings.Repeat("a", 64), 12, func(int64, int64) {}); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
}
