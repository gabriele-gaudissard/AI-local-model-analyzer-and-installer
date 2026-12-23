package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestLauncherMetadataMissingNeverInitializesStorage(t *testing.T) {
	root := filepath.Join(t.TempDir(), portableInternal)
	if _, e := restorePortableLauncher(root, false); e == nil {
		t.Fatal("missing payload reported success")
	}
	if _, e := os.Stat(root); !os.IsNotExist(e) {
		t.Fatal("missing data initialized")
	}
}
func TestPortableShellNativeRestoreAndMove(t *testing.T) {
	if os.Getenv("LOCALAI_UPDATE_INTEGRATION") != "1" {
		t.Skip("actual native binary integration")
	}
	build := t.TempDir()
	binary := filepath.Join(build, "application")
	if os.PathSeparator == '\\' {
		binary += ".exe"
	}
	cmd := exec.Command("go", "build", "-ldflags", "-X main.edition=universal", "-o", binary, ".")
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatal(e, string(out))
	}
	visible := filepath.Join(t.TempDir(), "drive é 日本語")
	root := filepath.Join(visible, portableInternal)
	id, _ := newConversationID()
	marker, _ := json.Marshal(portableManifest{1, id})
	if e := atomicWrite(filepath.Join(root, portableMarker), marker); e != nil {
		t.Fatal(e)
	}
	if e := copyVerified(context.Background(), binary, portableExecutable(root), func(int64) {}); e != nil {
		t.Fatal(e)
	}
	if e := writePortableShell(root, id); e != nil {
		t.Fatal(e)
	}
	sentinel := filepath.Join(root, "models", "unchanged")
	if e := atomicWrite(sentinel, []byte("existing model bytes")); e != nil {
		t.Fatal(e)
	}
	launcher := filepath.Join(visible, portableShellName())
	original, _ := fileDigest(launcher)
	if changed, e := restorePortableLauncher(root, false); e != nil || changed {
		t.Fatal("valid launcher modified", changed, e)
	}
	if e := os.Remove(launcher); e != nil {
		t.Fatal(e)
	}
	helper := exec.Command(filepath.Join(root, portableRestoreName()), "--no-browser")
	if out, e := helper.CombinedOutput(); e != nil {
		t.Fatal(e, string(out))
	}
	if h, _ := fileDigest(launcher); h != original {
		t.Fatal("offline launcher restore failed")
	}
	foreign := []byte("foreign file: preserve me")
	if e := os.WriteFile(launcher, foreign, 0700); e != nil {
		t.Fatal(e)
	}
	if _, e := restorePortableLauncher(root, false); e == nil {
		t.Fatal("foreign file overwritten without explanation")
	}
	if b, _ := os.ReadFile(launcher); string(b) != string(foreign) {
		t.Fatal("foreign file changed")
	}
	if _, e := restorePortableLauncher(root, true); e != nil {
		t.Fatal(e)
	}
	moved := visible + " moved"
	if e := os.Rename(visible, moved); e != nil {
		t.Fatal(e)
	}
	visible = moved
	root = filepath.Join(visible, portableInternal)
	launcher = filepath.Join(visible, portableShellName())
	stdout, e := os.Create(filepath.Join(build, "url.txt"))
	if e != nil {
		t.Fatal(e)
	}
	process := exec.Command(launcher, "--no-browser", "--chat")
	process.Stdout = stdout
	process.Stderr = stdout
	host := t.TempDir()
	process.Env = append(os.Environ(), "LOCALAPPDATA="+host)
	if e = process.Run(); e != nil {
		t.Fatal(e)
	}
	stdout.Close()
	var url string
	pattern := regexp.MustCompile(`http://127\.0\.0\.1:[0-9]+/\?chat=1#[a-f0-9]{64}`)
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		b, _ := os.ReadFile(filepath.Join(build, "url.txt"))
		url = pattern.FindString(string(b))
		if url != "" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if url == "" {
		b, _ := os.ReadFile(filepath.Join(build, "url.txt"))
		t.Fatal("restored visible launcher did not open real interface", string(b))
	}
	parts := strings.Split(url, "#")
	endpoint := strings.Split(parts[0], "?")[0]
	req, _ := http.NewRequest("POST", endpoint+"api/quit", strings.NewReader("{}"))
	req.Header.Set("X-LocalAI-Token", parts[1])
	response, e := localClient.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	io.Copy(io.Discard, response.Body)
	response.Body.Close()
	for i := 0; i < 100; i++ {
		if _, e := os.Stat(filepath.Join(root, "data", "sessions", "chat.json")); os.IsNotExist(e) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "models", "unchanged")); string(b) != "existing model bytes" {
		t.Fatal("model data changed")
	}
	payload := portableExecutable(root)
	if e = os.Rename(payload, payload+".missing"); e != nil {
		t.Fatal(e)
	}
	if _, e = restorePortableLauncher(root, false); e == nil {
		t.Fatal("missing internal payload reported success")
	}
}
func TestPortableLayoutMigrationPreservesForeignAndPCData(t *testing.T) {
	defer temporaryPortable(t)()
	legacy := portableRoot
	id := portableIdentity
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	if e = copyVerified(context.Background(), exe, portableExecutable(legacy), func(int64) {}); e != nil {
		t.Fatal(e)
	}
	local := memoryStore{Dir: t.TempDir(), Origin: "local"}
	r := putAssociated(t, local, "PC only fact")
	if e = atomicWrite(filepath.Join(legacy, "unrelated-user-file.txt"), []byte("foreign")); e != nil {
		t.Fatal(e)
	}
	if e = atomicWrite(filepath.Join(appDir(), "preferences.json"), []byte(`{"keep":true}`)); e != nil {
		t.Fatal(e)
	}
	helper, e := prepareLayoutMigration(legacy)
	if e != nil {
		t.Fatal(e)
	}
	hidden := filepath.Dir(helper)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if e = runLayoutMigration(ctx, hidden, func(string) {}); e != nil {
		t.Fatal(e)
	}
	marker, _ := os.ReadFile(filepath.Join(hidden, portableMarker))
	var m portableManifest
	if json.Unmarshal(marker, &m) != nil || m.ID != id {
		t.Fatal("identity changed")
	}
	if b, _ := os.ReadFile(filepath.Join(hidden, "data", "preferences.json")); string(b) != `{"keep":true}` {
		t.Fatal("settings lost")
	}
	if b, _ := os.ReadFile(filepath.Join(legacy, "unrelated-user-file.txt")); string(b) != "foreign" {
		t.Fatal("foreign file altered")
	}
	if got, e := local.read(r.ID); e != nil || got.Deleted {
		t.Fatal("PC data moved", e)
	}
}

func TestPortableLayoutMigrationInterruptedResume(t *testing.T) {
	defer temporaryPortable(t)()
	legacy := portableRoot
	exe, _ := os.Executable()
	if e := copyVerified(context.Background(), exe, portableExecutable(legacy), func(int64) {}); e != nil {
		t.Fatal(e)
	}
	atomicWrite(filepath.Join(appDir(), "preferences.json"), []byte(`{"preserved":true}`))
	if _, e := prepareLayoutMigration(legacy); e != nil {
		t.Fatal(e)
	}
	hidden := filepath.Join(legacy, portableInternal)
	// Reproduce a crash after a directory rename but before the journal write.
	s, _ := readLayoutState(hidden)
	snap := portableUpdateState{ID: s.ID}
	if e := snapshotPortableData(context.Background(), &snap); e != nil {
		t.Fatal(e)
	}
	s.BackupReady = true
	saveLayoutState(hidden, s)
	if e := os.Rename(filepath.Join(legacy, "data"), filepath.Join(hidden, "data")); e != nil {
		t.Fatal(e)
	}
	if e := checkLayoutMigration(portableExecutable(legacy)); e == nil {
		t.Fatal("new launch not fenced")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if e := runLayoutMigration(ctx, hidden, func(string) {}); e != nil {
		t.Fatal(e)
	}
	if b, _ := os.ReadFile(filepath.Join(hidden, "data", "preferences.json")); string(b) != `{"preserved":true}` {
		t.Fatal("interrupted migration data lost")
	}
	if e := checkLayoutMigration(portableExecutable(hidden)); e != nil {
		t.Fatal(e)
	}
}

func TestPortableInstallResumesAfterMarkerBeforeShell(t *testing.T) {
	if isPortable() {
		t.Fatal("unexpected portable global")
	}
	destination := t.TempDir()
	root, id, e := preparePortableDestination(destination, 1, false)
	if e != nil {
		t.Fatal(e)
	}
	if e = atomicWrite(filepath.Join(root, portableMarker), mustJSON(portableManifest{1, id.ID})); e != nil {
		t.Fatal(e)
	}
	resumed, got, e := preparePortableDestination(destination, 1, true)
	if e != nil || resumed != root || got.ID != id.ID {
		t.Fatal("cannot recover finalization interruption", got, e)
	}
	id.State = "complete"
	atomicWrite(filepath.Join(root, "installation.json"), mustJSON(id))
	if _, _, e = preparePortableDestination(destination, 1, true); e == nil {
		t.Fatal("completed install overwritten")
	}
}

// Actual legacy application -> migration helper -> hidden-layout application.
// This is an offline native-process test with disposable storage, not USB hardware.
func TestPortableLayoutMigrationNativeRoundTrip(t *testing.T) {
	if os.Getenv("LOCALAI_UPDATE_INTEGRATION") != "1" {
		t.Skip("actual native binary migration")
	}
	legacy := filepath.Join(t.TempDir(), "legacy é 日本語")
	hidden := filepath.Join(legacy, portableInternal)
	binary := portableExecutable(legacy)
	if e := os.MkdirAll(filepath.Dir(binary), 0700); e != nil {
		t.Fatal(e)
	}
	build := exec.Command("go", "build", "-ldflags", "-X main.edition=universal", "-o", binary, ".")
	if out, e := build.CombinedOutput(); e != nil {
		t.Fatal(e, string(out))
	}
	id, _ := newConversationID()
	if e := atomicWrite(filepath.Join(legacy, portableMarker), mustJSON(portableManifest{1, id})); e != nil {
		t.Fatal(e)
	}
	portableMemory := memoryStore{Dir: filepath.Join(legacy, "data", "memory", "default"), Origin: "usb"}
	u := putAssociated(t, portableMemory, "portable migration fact")
	memoryHash, _ := fileDigest(portableMemory.path(u.ID))
	atomicWrite(filepath.Join(legacy, "models", "unchanged"), []byte("model sentinel, no inference claim"))
	atomicWrite(filepath.Join(legacy, "foreign.txt"), []byte("foreign"))
	host := t.TempDir()
	pc := memoryStore{Dir: filepath.Join(host, "LocalAI-Universal", "memory", "default"), Origin: "local"}
	local := putAssociated(t, pc, "PC only fact")
	localHash, _ := fileDigest(pc.path(local.ID))
	cmd := exec.Command(binary, "--no-browser", "--web-advisor")
	cmd.Env = append(os.Environ(), "LOCALAPPDATA="+host)
	if e := cmd.Start(); e != nil {
		t.Fatal(e)
	}
	oldExited := make(chan struct{})
	go func() { cmd.Wait(); close(oldExited) }()
	call := func(info instanceInfo, route string) error {
		req, _ := http.NewRequest("POST", info.URL+"api/"+route, strings.NewReader("{\"Confirm\":true}"))
		req.Header.Set("X-LocalAI-Token", info.Token)
		resp, e := localClient.Do(req)
		if e != nil {
			return e
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != 200 || strings.Contains(string(raw), `"error"`) {
			return fmt.Errorf("%d %s", resp.StatusCode, raw)
		}
		return nil
	}
	waitRole := func(root string) instanceInfo {
		t.Helper()
		deadline := time.Now().Add(30 * time.Second)
		for time.Now().Before(deadline) {
			var info instanceInfo
			if raw, e := os.ReadFile(filepath.Join(root, "data", "sessions", "analyzer.json")); e == nil && json.Unmarshal(raw, &info) == nil && info.URL != "" {
				if call(info, "instance") == nil {
					return info
				}
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatal("migrated application did not become ready", root)
		return instanceInfo{}
	}
	defer func() {
		for _, root := range []string{legacy, hidden} {
			var info instanceInfo
			if raw, e := os.ReadFile(filepath.Join(root, "data", "sessions", "analyzer.json")); e == nil && json.Unmarshal(raw, &info) == nil {
				_ = call(info, "quit")
			}
		}
		select {
		case <-oldExited:
		case <-time.After(5 * time.Second):
			cmd.Process.Kill()
		}
	}()
	info := waitRole(legacy)
	if e := call(info, "portable/layout"); e != nil {
		t.Fatal(e)
	}
	next := waitRole(hidden)
	for _, item := range []struct{ path, hash string }{{filepath.Join(hidden, "data", "memory", "default", u.ID+".json"), memoryHash}, {pc.path(local.ID), localHash}} {
		if h, e := fileDigest(item.path); e != nil || h != item.hash {
			t.Fatal("migration changed data", item.path, e)
		}
	}
	if _, e := os.Stat(filepath.Join(hidden, "data", "memory", "default", local.ID+".json")); !os.IsNotExist(e) {
		t.Fatal("PC memory transferred without authorization")
	}
	if raw, _ := os.ReadFile(filepath.Join(legacy, "foreign.txt")); string(raw) != "foreign" {
		t.Fatal("foreign data changed")
	}
	if raw, _ := os.ReadFile(filepath.Join(hidden, "models", "unchanged")); string(raw) != "model sentinel, no inference claim" {
		t.Fatal("model sentinel changed")
	}
	if _, e := os.Stat(filepath.Join(legacy, portableShellName())); e != nil {
		t.Fatal(e)
	}
	if _, e := restorePortableLauncher(hidden, false); e != nil {
		t.Fatal(e)
	}
	if e := call(next, "quit"); e != nil {
		t.Fatal(e)
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if _, e := os.Stat(filepath.Join(hidden, "data", "sessions", "analyzer.json")); os.IsNotExist(e) {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("migrated app did not release its role")
}
