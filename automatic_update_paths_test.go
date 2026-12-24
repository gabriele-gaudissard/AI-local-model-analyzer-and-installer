package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPortableUpdateScheduleDoesNotReuseAnotherPlatformState(t *testing.T) {
	root := filepath.Join(t.TempDir(), "USB moved-é")
	if e := os.MkdirAll(root, 0700); e != nil {
		t.Fatal(e)
	}
	foreign := "darwin-arm64"
	if foreign == platformKey() {
		foreign = "windows-amd64"
	}
	path := filepath.Join(root, "automatic-updates", foreign, "check.json")
	before, _ := json.Marshal(automaticUpdateCheckState{Schema: 1, NextAttempt: time.Now().Add(4 * time.Hour).Unix(), Phase: "prepared-restart-required", AvailableVersion: "99.0.0"})
	if e := atomicWrite(path, before); e != nil {
		t.Fatal(e)
	}
	calls := 0
	if e := automaticUpdateCheckOnce(context.Background(), root, time.Now(), func(context.Context) (*updateInfo, error) { calls++; return nil, nil }, nil); e != nil {
		t.Fatal(e)
	}
	if calls != 1 {
		t.Fatal("another platform suppressed the startup check")
	}
	if after, e := os.ReadFile(path); e != nil || string(after) != string(before) {
		t.Fatal("another platform's prepared update was changed", e)
	}
	if _, e := os.Stat(automaticUpdateStatusPath(root)); e != nil {
		t.Fatal("current platform status missing", e)
	}
}
