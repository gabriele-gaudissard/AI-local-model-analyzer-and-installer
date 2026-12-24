package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestUpdateMarkerPreservesAnotherOperation(t *testing.T) {
	p := filepath.Join(t.TempDir(), "active.json")
	ctx := context.Background()
	if e := createUpdateMarker(ctx, p, "new-operation"); e != nil {
		t.Fatal(e)
	}
	if e := clearUpdateMarker(ctx, p, "old-operation"); e == nil {
		t.Fatal("stale recovery removed another update")
	}
	if e := createUpdateMarker(ctx, p, "replacement-operation"); e == nil {
		t.Fatal("active update was overwritten")
	}
	if b, e := os.ReadFile(p); e != nil || string(b) != "new-operation" {
		t.Fatal("independent marker changed", e)
	}
	if e := clearUpdateMarker(ctx, p, "new-operation"); e != nil {
		t.Fatal(e)
	}
	if e := clearUpdateMarker(ctx, p, "new-operation"); e != nil {
		t.Fatal("already completed recovery was not idempotent", e)
	}
}
