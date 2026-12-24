package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestPortableUpdateNativeRoundTrip(t *testing.T) {
	previousVersion := appVersion
	appVersion = "4.6.0"
	defer func() { appVersion = previousVersion }()
	if os.Getenv("LOCALAI_UPDATE_INTEGRATION") != "1" {
		t.Skip("requires native Go build toolchain; enabled in CI")
	}
	build := t.TempDir()
	suffix := ""
	if strings.HasSuffix(portableExecutable("x"), ".exe") {
		suffix = ".exe"
	}
	oldBin := filepath.Join(build, "old"+suffix)
	newBin := filepath.Join(build, "new"+suffix)
	for _, b := range []struct{ path, version string }{{oldBin, "4.6.0"}, {newBin, "4.6.1"}} {
		cmd := exec.Command("go", "build", "-ldflags", "-X main.edition=universal -X main.appVersion="+b.version, "-o", b.path, ".")
		if out, e := cmd.CombinedOutput(); e != nil {
			t.Fatalf("build %s: %v\n%s", b.version, e, out)
		}
	}
	for _, testMode := range []string{"success", "failed-health-rollback", "interrupted-recovery", "automatic-offline", "automatic-offline-rollback"} {
		t.Run(testMode, func(t *testing.T) {
			if strings.HasPrefix(testMode, "automatic-offline") && runtime.GOOS != "linux" {
				t.Skip("automatic launch path currently verified on native Linux; other platforms remain pending")
			}
			fail := testMode != "success" && testMode != "automatic-offline"
			restore := temporaryPortable(t)
			defer restore()
			outer := portableRoot
			portableRoot = filepath.Join(outer, portableInternal)
			os.MkdirAll(appDir(), 0700)
			atomicWrite(filepath.Join(portableRoot, portableMarker), mustJSON(portableManifest{1, portableIdentity}))
			ctx := context.Background()
			id, _ := newConversationID()
			target := portableExecutable(portableRoot)
			if e := copyVerified(ctx, oldBin, target, func(int64) {}); e != nil {
				t.Fatal(e)
			}
			if e := writePortableShell(portableRoot, portableIdentity); e != nil {
				t.Fatal(e)
			}
			dir := portableUpdateDir(id)
			candidate := filepath.Join(dir, "candidate")
			if e := copyVerified(ctx, newBin, candidate, func(int64) {}); e != nil {
				t.Fatal(e)
			}
			helper := filepath.Join(dir, "updater"+suffix)
			if e := copyVerified(ctx, oldBin, helper, func(int64) {}); e != nil {
				t.Fatal(e)
			}
			oldHash, _ := fileDigest(oldBin)
			newHash, _ := fileDigest(newBin)
			token, _ := newConversationID()
			version := "4.6.1"
			if testMode == "failed-health-rollback" || testMode == "automatic-offline-rollback" {
				version = "4.6.2"
			}
			s := portableUpdateState{Schema: 1, ID: id, InstallationID: portableIdentity, Target: filepath.ToSlash(relativePortableExecutable()), OldHash: oldHash, NewHash: newHash, Version: version, Phase: "prepared", TrialToken: token, MemorySchema: memorySchema, ConversationSchema: conversationSchema}
			if e := atomicWrite(filepath.Join(appDir(), "preferences.json"), []byte("{\"preference\":\"preserved\"}")); e != nil {
				t.Fatal(e)
			}
			store := memoryStore{Dir: filepath.Join(appDir(), "memory", "default"), Origin: "usb", Check: verifyPortablePresence}
			forgotten, _ := newMemory("private test fact", "")
			if e := store.write(forgotten, ""); e != nil {
				t.Fatal(e)
			}
			manager := &memoryManager{usb: store}
			if _, e := manager.forget(ctx, []memoryTarget{{"usb", forgotten.ID, forgotten.Revision}}); e != nil {
				t.Fatal(e)
			}
			if e := savePortableUpdate(s); e != nil {
				t.Fatal(e)
			}
			if e := atomicWrite(filepath.Join(portableRoot, "updates", "active.json"), []byte(id)); e != nil {
				t.Fatal(e)
			}
			action := "--portable-apply"
			if testMode == "interrupted-recovery" {
				if e := copyVerified(ctx, target, filepath.Join(dir, "previous"), func(int64) {}); e != nil {
					t.Fatal(e)
				}
				if e := snapshotPortableData(ctx, &s); e != nil {
					t.Fatal(e)
				}
				if e := copyVerified(ctx, newBin, target, func(int64) {}); e != nil {
					t.Fatal(e)
				}
				if e := atomicWrite(filepath.Join(appDir(), "preferences.json"), []byte("{\"Schema\":99,\"new-version-only\":true}")); e != nil {
					t.Fatal(e)
				}
				if e := atomicWrite(filepath.Join(appDir(), "memory", "new-schema.json"), []byte("{\"Schema\":99}")); e != nil {
					t.Fatal(e)
				}
				s.Phase = "trial"
				if e := savePortableUpdate(s); e != nil {
					t.Fatal(e)
				}
				action = "--portable-recover"
			}
			if strings.HasPrefix(testMode, "automatic-offline") {
				// The download uses a synthetic HTTP transport, but activation,
				// replacement, app startup and rollback engine are real native processes.
				os.Remove(filepath.Join(portableRoot, "updates", "active.json"))
				b, e := os.ReadFile(newBin)
				if e != nil {
					t.Fatal(e)
				}
				u := &updateInfo{Version: version, Tag: "v" + version, Asset: updateAsset(), Hash: newHash, Size: int64(len(b))}
				manifest := map[string]any{"Version": version, "MemorySchema": memorySchema, "ConversationSchema": conversationSchema, "ConfigSchema": profileSchema, "UpdateProtocol": 1, "MemoryDeletionSchema": 2, "Channel": "stable", "SourceCommit": strings.Repeat("a", 40), "Assets": map[string]any{platformKey(): map[string]any{"Asset": u.Asset, "Hash": newHash, "Size": u.Size}}}
				raw, _ := json.Marshal(manifest)
				originalClient, originalTransport := updateClient, http.DefaultTransport
				transport := updateMetadataTransport(func(r *http.Request) (*http.Response, error) {
					body := b
					if strings.HasSuffix(r.URL.Path, "UPDATE-MANIFEST.json") {
						body = raw
					}
					return &http.Response{StatusCode: 200, ContentLength: int64(len(body)), Body: io.NopCloser(bytes.NewReader(body)), Header: make(http.Header)}, nil
				})
				updateClient = &http.Client{Transport: transport}
				http.DefaultTransport = transport
				_, e = prepareAutomaticUpdate(ctx, appDir(), u)
				updateClient = originalClient
				http.DefaultTransport = originalTransport
				if e != nil {
					t.Fatal(e)
				}
				t.Setenv("BROWSER", "/bin/true")
				// Hold a peer role: no activation may start or interrupt it.
				peer, e := lockStorage(ctx, filepath.Join(appDir(), "sessions", "chat.lock"))
				if e != nil {
					t.Fatal(e)
				}
				bounded, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
				e = activatePreparedPortableUpdate(bounded, appDir(), false)
				cancel()
				peer.Close()
				if e == nil {
					t.Fatal("update interrupted a live peer")
				}
				if hash, _ := fileDigest(target); hash != oldHash {
					t.Fatal("active peer application changed")
				}
				if e = activatePreparedPortableUpdate(ctx, appDir(), false); e != nil {
					t.Fatal(e)
				}
				id = digest([]byte(portableIdentity + newHash + version))[:32]
				deadline := time.Now().Add(45 * time.Second)
				for time.Now().Before(deadline) {
					state, e := readPortableUpdate(id)
					if e == nil && state.Phase == "committed" {
						break
					}
					if e == nil && state.Phase == "rolled-back" {
						if !fail {
							t.Fatal(state.Error)
						}
						break
					}
					time.Sleep(50 * time.Millisecond)
				}
			} else {
				cmd := exec.Command(helper, action, id, "--no-browser")
				if out, e := cmd.CombinedOutput(); e != nil {
					t.Fatalf("update helper %v\n%s", e, out)
				}
			}
			finished, e := readPortableUpdate(id)
			if e != nil {
				t.Fatal(e)
			}
			expected := "committed"
			hash := newHash
			if fail {
				expected = "rolled-back"
				hash = oldHash
			}
			if finished.Phase != expected {
				t.Fatalf("phase=%s error=%s", finished.Phase, finished.Error)
			}
			if got, e := fileDigest(target); e != nil || got != hash {
				t.Fatal("executable result", got, e)
			}
			for _, p := range []string{shellFile(portableRoot, "visible"), shellFile(portableRoot, "restore")} {
				if got, e := fileDigest(p); e != nil || got != hash {
					t.Fatal("launcher/helper incoherent", p, got, e)
				}
			}
			metadata, e := readPortableShell(portableRoot)
			if e != nil || metadata.Platforms[platformKey()].Hash != hash {
				t.Fatal("shell metadata rollback", metadata, e)
			}
			if b, e := os.ReadFile(filepath.Join(appDir(), "preferences.json")); e != nil || string(b) != "{\"preference\":\"preserved\"}" {
				t.Fatal("data lost", string(b), e)
			}
			if blocked, e := store.forgotten(forgotten); e != nil || !blocked {
				t.Fatal("forgetting control lost through update/rollback", blocked, e)
			}
			if rows := mergeMemory([]memoryStore{store}); len(rows.Entries) != 0 {
				t.Fatal("forgotten data reactivated", rows)
			}
			if !fail {
				raw, e := os.ReadFile(filepath.Join(appDir(), "sessions", "analyzer.json"))
				if e != nil {
					t.Fatal(e)
				}
				var info instanceInfo
				if e = json.Unmarshal(raw, &info); e != nil {
					t.Fatal(e)
				}
				req, _ := http.NewRequest("POST", info.URL+"api/quit", strings.NewReader("{}"))
				req.Header.Set("X-LocalAI-Token", info.Token)
				resp, e := localClient.Do(req)
				if e != nil {
					t.Fatal(e)
				}
				resp.Body.Close()
				deadline := time.Now().Add(5 * time.Second)
				for time.Now().Before(deadline) {
					if _, e = os.Stat(filepath.Join(appDir(), "sessions", "analyzer.json")); os.IsNotExist(e) {
						break
					}
					time.Sleep(50 * time.Millisecond)
				}
			}
		})
	}
}
