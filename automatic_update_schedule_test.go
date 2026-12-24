package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestAutomaticUpdateChecksAreInstallationScoped(t *testing.T) {
	root := t.TempDir()
	var calls atomic.Int32
	var wg sync.WaitGroup
	now := time.Now()
	probe := func(context.Context) (*updateInfo, error) { calls.Add(1); return nil, nil }
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _ = automaticUpdateCheckOnce(context.Background(), root, now, probe, nil) }()
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatal("duplicate checks", calls.Load())
	}
	if e := automaticUpdateCheckOnce(context.Background(), root, now.Add(5*time.Hour), probe, nil); e != nil {
		t.Fatal(e)
	}
	if calls.Load() != 2 {
		t.Fatal("periodic check missing")
	}
}
func TestAutomaticUpdateCheckCancellationStopsWorker(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	started, done := make(chan struct{}), make(chan struct{})
	probe := func(ctx context.Context) (*updateInfo, error) { close(started); <-ctx.Done(); return nil, ctx.Err() }
	go func() { runAutomaticUpdateChecks(ctx, t.TempDir(), probe, nil); close(done) }()
	<-started
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker remained after application cancellation")
	}
}
func TestAutomaticUpdatePreparationIsNotReportedInstalled(t *testing.T) {
	root := t.TempDir()
	probe := func(context.Context) (*updateInfo, error) { return &updateInfo{Version: "99.0.0"}, nil }
	prepare := func(context.Context, string, *updateInfo) (preparedAutomaticUpdate, error) {
		return preparedAutomaticUpdate{Phase: "prepared"}, nil
	}
	if e := automaticUpdateCheckOnce(context.Background(), root, time.Now(), probe, prepare); e != nil {
		t.Fatal(e)
	}
	b, _ := os.ReadFile(filepath.Join(root, "automatic-update-check.json"))
	var state automaticUpdateCheckState
	json.Unmarshal(b, &state)
	if state.Phase != "prepared-restart-required" {
		t.Fatal(state)
	}
}
