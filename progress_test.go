package main

import (
	"strings"
	"testing"
	"time"
)

func TestTransferETA(t *testing.T) {
	now := time.Unix(100, 0)
	var m transferMeter
	m.sample(now, 4_000_000_000, 10_000_000_000)
	if !strings.Contains(m.status(now), "Calcolo") {
		t.Fatal(m.status(now))
	}
	m.sample(now.Add(time.Second), 5_000_000_000, 10_000_000_000)
	if !strings.Contains(m.status(now.Add(time.Second)), "00:00:05") {
		t.Fatal(m.status(now.Add(time.Second)))
	}
	if !strings.Contains(m.status(now.Add(12*time.Second)), "attesa") {
		t.Fatal("stalled ETA")
	}
	m.sample(now.Add(13*time.Second), 10_000_000_000, 10_000_000_000)
	if m.status(now.Add(13*time.Second)) != "Download completato." {
		t.Fatal("completion")
	}
}
func TestTransferUnknownAndReset(t *testing.T) {
	now := time.Unix(100, 0)
	var m transferMeter
	m.sample(now, 0, -1)
	m.sample(now.Add(time.Second), 1000000, -1)
	if strings.Contains(m.status(now.Add(time.Second)), "stimato") {
		t.Fatal("unknown total")
	}
	m.sample(now.Add(2*time.Second), 0, 10000000)
	if m.rate != 0 {
		t.Fatal("reset")
	}
}
