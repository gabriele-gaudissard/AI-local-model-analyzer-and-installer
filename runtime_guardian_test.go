package main

import (
	"bytes"
	"context"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRuntimeGuardianHelper(t *testing.T) {
	if os.Getenv("LOCALAI_GUARDIAN_TEST") != "1" {
		return
	}
	if contains(os.Args, "--owned-runtime") {
		runRuntimeGuardian()
		return
	}
	listener, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer listener.Close()
	marker := os.Getenv("LOCALAI_GUARDIAN_ADDRESS")
	// Expose the file before its value is complete, as a normal WriteFile can.
	// Readiness must wait for a valid address rather than treating existence as ready.
	for _, partial := range []string{"", "127.0.0.1:"} {
		if e = os.WriteFile(marker, []byte(partial), 0600); e != nil {
			t.Fatal(e)
		}
		time.Sleep(25 * time.Millisecond)
	}
	if e = os.WriteFile(marker, []byte(listener.Addr().String()), 0600); e != nil {
		t.Fatal(e)
	}
	// This child stands in for a runtime and must be stopped on parent-pipe EOF.
	time.Sleep(30 * time.Second)
}
func TestGuardedRuntimeStopsOnPipeLoss(t *testing.T) {
	self, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command(self, "-test.run=TestRuntimeGuardianHelper")
	addressFile := filepath.Join(t.TempDir(), "runtime-address")
	cmd.Env = append(os.Environ(), "LOCALAI_GUARDIAN_TEST=1", "LOCALAI_GUARDIAN_ADDRESS="+addressFile)
	configureOwnedProcess(cmd)
	var logs bytes.Buffer
	cmd.Stdout = &logs
	cmd.Stderr = &logs
	original := []string{self, "-test.run=TestRuntimeGuardianHelper"}
	pipe, e := cmd.StdinPipe()
	if e != nil {
		t.Fatal(e)
	}
	cmd.Args = []string{self, "-test.run=TestRuntimeGuardianHelper", "--", "--owned-runtime"}
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	tree, e := ownProcess(cmd)
	if e != nil {
		pipe.Close()
		cmd.Process.Kill()
		cmd.Wait()
		t.Fatal(e)
	}
	exited := make(chan struct{})
	var waitError error
	go func() { waitError = cmd.Wait(); close(exited) }()
	cleanupDone := false
	stop := func() {
		if cleanupDone {
			return
		}
		cleanupDone = true
		pipe.Close()
		tree.stop()
		select {
		case <-exited:
		case <-time.After(5 * time.Second):
		}
	}
	defer stop()
	if _, e = pipe.Write(append(mustJSON(original), '\n')); e != nil {
		stop()
		t.Fatal(e)
	}
	var address string
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if raw, e := os.ReadFile(addressFile); e == nil {
			if candidate, err := netip.ParseAddrPort(string(raw)); err == nil && candidate.Addr().IsLoopback() && candidate.Port() != 0 {
				address = candidate.String()
				break
			}
		}
		select {
		case <-exited:
			t.Fatalf("guardian exited before runtime readiness: %v\n%s", waitError, logs.String())
		case <-time.After(10 * time.Millisecond):
		}
	}
	if address == "" {
		stop()
		select {
		case <-exited:
			t.Fatalf("guarded runtime readiness deadline: %v\n%s", waitError, logs.String())
		default:
			t.Fatal("guarded runtime readiness deadline; guardian unresponsive")
		}
	}
	conn, e := net.DialTimeout("tcp4", address, time.Second)
	if e != nil {
		t.Fatal(e)
	}
	conn.Close()
	pipe.Close()
	select {
	case <-exited:
	case <-time.After(5 * time.Second):
		t.Fatal("guardian did not exit on pipe loss")
	}
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		conn, e := net.DialTimeout("tcp4", address, 100*time.Millisecond)
		if e != nil {
			return
		}
		conn.Close()
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("runtime survived loss of owner pipe beyond the shutdown deadline")
}
func TestMemoryMoveHoldsDestinationLock(t *testing.T) {
	src := memoryStore{Dir: t.TempDir()}
	dst := memoryStore{Dir: t.TempDir()}
	r, _ := newMemory("protected source", "")
	if e := src.write(r, ""); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	lock, e := lockStorage(ctx, strings.TrimSuffix(dst.Dir, "/")+"/write.lock")
	if e != nil {
		t.Fatal(e)
	}
	result := make(chan error, 1)
	go func() { result <- transferMemory(src, dst, r.ID, r.Revision, true) }()
	select {
	case e := <-result:
		lock.Close()
		t.Fatal("move ignored destination lock", e)
	case <-time.After(100 * time.Millisecond):
	}
	original, e := src.read(r.ID)
	if e != nil || original.Deleted {
		lock.Close()
		t.Fatal("source removed before destination verified")
	}
	lock.Close()
	if e = <-result; e != nil {
		t.Fatal(e)
	}
}
