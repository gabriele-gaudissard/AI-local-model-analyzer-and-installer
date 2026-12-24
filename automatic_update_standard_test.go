package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestStandardUpdateNativePairedRollback(t *testing.T) {
	if os.Getenv("LOCALAI_UPDATE_INTEGRATION") != "1" {
		t.Skip("native application/helper build enabled in CI")
	}
	build := t.TempDir()
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	oldBin, newBin := filepath.Join(build, "old"+suffix), filepath.Join(build, "new"+suffix)
	for _, v := range []struct{ path, version string }{{oldBin, "4.6.0"}, {newBin, "4.6.1"}} {
		cmd := exec.Command(filepath.Join(runtime.GOROOT(), "bin", "go"+suffix), "build", "-ldflags", "-X main.edition=universal -X main.appVersion="+v.version, "-o", v.path, ".")
		if out, e := cmd.CombinedOutput(); e != nil {
			t.Fatalf("build: %v %s", e, out)
		}
	}
	beforeEdition := edition
	edition = "universal"
	defer func() { edition = beforeEdition }()
	for _, mode := range []string{"success", "failed-health", "failed-chat-metadata", "interrupted-recovery", "normal-analyzer-restart", "normal-chat-restart"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("LOCALAPPDATA", t.TempDir())
			root := appDir()
			os.MkdirAll(root, 0700)
			analyzer := filepath.Join(t.TempDir(), "Analyzer"+suffix)
			chat := chatExecutable()
			for _, p := range []string{analyzer, chat} {
				if e := copyVerified(context.Background(), oldBin, p, func(int64) {}); e != nil {
					t.Fatal(e)
				}
			}
			if mode == "failed-chat-metadata" {
				if e := os.MkdirAll(chat+".version", 0700); e != nil {
					t.Fatal(e)
				}
			}
			oldHash, _ := fileDigest(oldBin)
			hash, _ := fileDigest(newBin)
			st, _ := os.Stat(newBin)
			version := "4.6.1"
			if mode == "failed-health" {
				version = "4.6.2"
			}
			dir := standardUpdateDir(hash)
			os.MkdirAll(dir, 0700)
			copyVerified(context.Background(), newBin, filepath.Join(dir, "candidate"), func(int64) {})
			ready := preparedAutomaticUpdate{1, version, updateAsset(), hash, strings.Repeat("a", 40), "prepared", st.Size(), false}
			b, _ := json.Marshal(ready)
			atomicWrite(filepath.Join(dir, "state.json"), b)
			atomicWrite(automaticUpdateIndexPath(root), []byte(hash))
			manifest := portableUpdateManifest{Version: version, MemorySchema: memorySchema, ConversationSchema: conversationSchema, ConfigSchema: profileSchema, UpdateProtocol: 1, MemoryDeletionSchema: 2}
			manifest.Assets = map[string]struct {
				Asset, Hash string
				Size        int64
			}{platformKey(): {updateAsset(), hash, st.Size()}}
			atomicWrite(filepath.Join(dir, "manifest.json"), manifestForPreparedUpdate(manifest, "stable", ready.SourceCommit))
			atomicWrite(filepath.Join(root, "preferences.json"), []byte(`{"preference":"preserved"}`))
			model := filepath.Join(root, "gguf", "existing.gguf")
			atomicWrite(model, []byte("existing model sentinel"))
			store := memoryStore{Dir: filepath.Join(root, "memory", "default"), Origin: "local"}
			record, _ := newMemory("private test name", "")
			if e := store.write(record, ""); e != nil {
				t.Fatal(e)
			}
			manager := &memoryManager{local: store, hostAllowed: true}
			if _, e := manager.forget(context.Background(), []memoryTarget{{"local", record.ID, record.Revision}}); e != nil {
				t.Fatal(e)
			}
			token, _ := newConversationID()
			state := standardUpdateState{Schema: 1, Version: version, Hash: hash, Phase: "prepared", Token: token, Targets: []standardUpdateTarget{{analyzer, oldHash}, {chat, oldHash}}}
			if e := saveStandardUpdate(state); e != nil {
				t.Fatal(e)
			}
			normal := strings.HasPrefix(mode, "normal-")
			if !normal {
				atomicWrite(standardUpdateActive(), []byte(hash))
			}
			if normal && runtime.GOOS != "linux" {
				t.Skip("normal-launch relay currently exercised on Linux; other native UI paths require their own acceptance")
			}
			if normal {
				t.Setenv("GITHUB_ACTIONS", "false")
				stub := t.TempDir()
				if e := os.WriteFile(filepath.Join(stub, "xdg-open"), []byte("#!/bin/sh\nexit 0\n"), 0700); e != nil {
					t.Fatal(e)
				}
				t.Setenv("PATH", stub+string(os.PathListSeparator)+os.Getenv("PATH"))
				atomicWrite(filepath.Join(root, "analyzer-path.txt"), []byte(analyzer))
				if mode == "normal-analyzer-restart" {
					peer := exec.Command(chat, "--chat", "--no-browser", "--skip-update")
					if e := peer.Start(); e != nil {
						t.Fatal(e)
					}
					t.Cleanup(func() { _ = peer.Process.Kill() })
					waitStandardRole(t, root, "chat")
					first := exec.Command(analyzer, "--web-advisor")
					if e := first.Start(); e != nil {
						t.Fatal(e)
					}
					t.Cleanup(func() { _ = first.Process.Kill() })
					waitStandardRole(t, root, "analyzer")
					if h, _ := fileDigest(analyzer); h != oldHash {
						t.Fatal("live peer was updated")
					}
					quitStandardRole(t, root, "analyzer")
					quitStandardRole(t, root, "chat")
					first.Wait()
					peer.Wait()
				}
				target, args := analyzer, []string{"--web-advisor"}
				if mode == "normal-chat-restart" {
					target, args = chat, []string{"--chat"}
				}
				launchCtx, stopLaunch := context.WithTimeout(context.Background(), 30*time.Second)
				defer stopLaunch()
				launch := exec.CommandContext(launchCtx, target, args...)
				if out, e := launch.CombinedOutput(); e != nil {
					t.Fatalf("normal launch relay: %v %s", e, out)
				}
				deadline := time.Now().Add(45 * time.Second)
				for time.Now().Before(deadline) {
					current, e := readStandardUpdate(hash)
					if e == nil && current.Phase == "committed" {
						if _, maintenance := os.Stat(standardUpdateActive()); os.IsNotExist(maintenance) {
							break
						}
					}
					if e == nil && current.Phase == "rolled-back" {
						t.Fatal(current.Error)
					}
					time.Sleep(50 * time.Millisecond)
				}
			} else if mode == "interrupted-recovery" {
				for i, p := range state.Targets {
					copyVerified(context.Background(), p.Path, filepath.Join(dir, fmtPrevious(i)), func(int64) {})
				}
				if e := snapshotStandardData(context.Background(), &state); e != nil {
					t.Fatal(e)
				}
				copyVerified(context.Background(), newBin, analyzer, func(int64) {})
				state.Phase = "replacing"
				saveStandardUpdate(state)
				atomicWrite(filepath.Join(root, "preferences.json"), []byte(`{"Schema":99}`))
				atomicWrite(filepath.Join(root, "memory", "new-schema.json"), []byte(`{"Schema":99}`))
				if e := runStandardUpdate(hash, true); e != nil {
					t.Fatal(e)
				}
			} else {
				helper := filepath.Join(dir, "updater"+suffix)
				copyVerified(context.Background(), oldBin, helper, func(int64) {})
				cmd := exec.Command(helper, "--standard-apply-update", hash, "--no-browser")
				if out, e := cmd.CombinedOutput(); e != nil {
					t.Fatalf("helper: %v %s", e, out)
				}
			}
			state, e := readStandardUpdate(hash)
			if e != nil {
				t.Fatal(e)
			}
			expected, expectedHash := "rolled-back", oldHash
			if mode == "success" || normal {
				expected, expectedHash = "committed", hash
			}
			if state.Phase != expected {
				t.Fatal(state.Phase, state.Error)
			}
			for _, p := range state.Targets {
				if h, e := fileDigest(p.Path); e != nil || h != expectedHash {
					t.Fatal("paired application mismatch", p, h, e)
				}
			}
			if b, e := os.ReadFile(filepath.Join(root, "preferences.json")); e != nil || string(b) != `{"preference":"preserved"}` {
				t.Fatal("preferences lost", string(b), e)
			}
			if b, e := os.ReadFile(model); e != nil || string(b) != "existing model sentinel" {
				t.Fatal("model lost", e)
			}
			if blocked, e := store.forgotten(record); e != nil || !blocked {
				t.Fatal("forgetting control lost", e)
			}
			if mode == "success" || normal {
				role := "analyzer"
				if mode == "normal-chat-restart" {
					role = "chat"
				}
				b, e := os.ReadFile(filepath.Join(root, "sessions", role+".json"))
				if e != nil {
					t.Fatal(e)
				}
				var info instanceInfo
				json.Unmarshal(b, &info)
				t.Cleanup(func() {
					q, stop := context.WithTimeout(context.Background(), 3*time.Second)
					defer stop()
					req, _ := http.NewRequestWithContext(q, "POST", info.URL+"api/quit", strings.NewReader(`{"CancelActive":true}`))
					req.Header.Set("X-LocalAI-Token", info.Token)
					if response, e := localClient.Do(req); e == nil {
						response.Body.Close()
					}
				})
				// After commit the live trial accepts normal API calls again.
				req, _ := http.NewRequest("POST", info.URL+"api/preferences", nil)
				req.Header.Set("X-LocalAI-Token", info.Token)
				resp, e := localClient.Do(req)
				if e != nil {
					t.Fatal(e)
				}
				resp.Body.Close()
				if resp.StatusCode != 200 {
					t.Fatal("committed server remained read-only", resp.StatusCode)
				}
				if mode == "normal-chat-restart" {
					state, e := readAutomaticUpdateStatus(root)
					if e != nil {
						t.Fatal(e)
					}
					state.NextAttempt = time.Now().Add(-time.Minute).Unix()
					state.Phase = "committed"
					raw, _ := json.Marshal(state)
					if e = atomicWrite(automaticUpdateStatusPath(root), raw); e != nil {
						t.Fatal(e)
					}
					deadline := time.Now().Add(85 * time.Second)
					observed := false
					for time.Now().Before(deadline) {
						current, e := readAutomaticUpdateStatus(root)
						if e == nil && current.Phase != "committed" {
							observed = true
							t.Log("Native post-update periodic check observed:", current.Phase, "(remote download/application is verified separately)")
							break
						}
						time.Sleep(200 * time.Millisecond)
					}
					if !observed {
						t.Fatal("internal trial flags disabled periodic checks for the live updated session")
					}
				}
				req, _ = http.NewRequest("POST", info.URL+"api/quit", strings.NewReader(`{}`))
				req.Header.Set("X-LocalAI-Token", info.Token)
				resp, e = localClient.Do(req)
				if e != nil {
					t.Fatal(e)
				}
				resp.Body.Close()
				deadline := time.Now().Add(35 * time.Second)
				for time.Now().Before(deadline) {
					if _, e = os.Stat(filepath.Join(root, "sessions", role+".json")); os.IsNotExist(e) {
						break
					}
					time.Sleep(50 * time.Millisecond)
				}
				if _, e = os.Stat(filepath.Join(root, "sessions", role+".json")); !os.IsNotExist(e) {
					t.Fatal("updated process retained its session after controlled quit", e)
				}
			}
		})
	}
}

func fmtPrevious(i int) string {
	if i == 0 {
		return "previous-0"
	}
	return "previous-1"
}

func waitStandardRole(t *testing.T, root, role string) instanceInfo {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		b, e := os.ReadFile(filepath.Join(root, "sessions", role+".json"))
		var info instanceInfo
		if e == nil && json.Unmarshal(b, &info) == nil && instanceURLPattern.MatchString(info.URL) {
			req, _ := http.NewRequest("POST", info.URL+"api/instance", nil)
			req.Header.Set("X-LocalAI-Token", info.Token)
			if response, e := localClient.Do(req); e == nil {
				response.Body.Close()
				if response.StatusCode == 200 {
					return info
				}
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("interface role did not become ready", role)
	return instanceInfo{}
}
func quitStandardRole(t *testing.T, root, role string) {
	t.Helper()
	info := waitStandardRole(t, root, role)
	req, _ := http.NewRequest("POST", info.URL+"api/quit", strings.NewReader(`{"CancelActive":true}`))
	req.Header.Set("X-LocalAI-Token", info.Token)
	response, e := localClient.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	response.Body.Close()
	if response.StatusCode != 200 {
		t.Fatal("controlled exit failed", response.StatusCode)
	}
}
