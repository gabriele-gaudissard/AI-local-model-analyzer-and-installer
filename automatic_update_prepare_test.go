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
)

func TestAutomaticPreparationVerifiesExecutableButDoesNotInstall(t *testing.T) {
	fixture := t.TempDir()
	os.WriteFile(filepath.Join(fixture, "go.mod"), []byte("module localai\n\ngo 1.23.0\n"), 0600)
	os.WriteFile(filepath.Join(fixture, "main.go"), []byte("package main\nfunc main(){}\n"), 0600)
	binary := filepath.Join(fixture, "fixture")
	goName := "go"
	if runtime.GOOS == "windows" {
		goName += ".exe"
	}
	cmd := exec.Command(filepath.Join(runtime.GOROOT(), "bin", goName), "build", "-buildvcs=false", "-o", binary, ".")
	cmd.Dir = fixture
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off", "GOTOOLCHAIN=local")
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("fixture build: %v %s", e, out)
	}
	data, e := os.ReadFile(binary)
	if e != nil {
		t.Fatal(e)
	}
	root := t.TempDir()
	u := &updateInfo{Version: "99.0.0", Tag: "v99.0.0", Asset: updateAsset(), Hash: digest(data), Size: int64(len(data))}
	m := map[string]any{"Version": u.Version, "MemorySchema": memorySchema, "ConversationSchema": conversationSchema, "ConfigSchema": profileSchema, "UpdateProtocol": 1, "MemoryDeletionSchema": 2, "Channel": "stable", "SourceCommit": strings.Repeat("b", 40), "Assets": map[string]any{platformKey(): map[string]any{"Asset": u.Asset, "Hash": u.Hash, "Size": u.Size}}}
	raw, _ := json.Marshal(m)
	oldClient, oldTransport := updateClient, http.DefaultTransport
	defer func() { updateClient = oldClient; http.DefaultTransport = oldTransport }()
	transport := updateMetadataTransport(func(r *http.Request) (*http.Response, error) {
		b := data
		if strings.HasSuffix(r.URL.Path, "UPDATE-MANIFEST.json") {
			b = raw
		}
		return &http.Response{StatusCode: 200, ContentLength: int64(len(b)), Body: io.NopCloser(bytes.NewReader(b)), Header: make(http.Header)}, nil
	})
	updateClient = &http.Client{Transport: transport}
	http.DefaultTransport = transport
	prepared, e := prepareAutomaticUpdate(context.Background(), root, u)
	if e != nil {
		t.Fatal(e)
	}
	if prepared.Phase != "prepared" {
		t.Fatal(prepared)
	}
	path := filepath.Join(automaticUpdatePlatformDir(root), u.Hash, "candidate")
	if h, e := fileDigest(path); e != nil || h != u.Hash {
		t.Fatal(h, e)
	}
	b, _ := os.ReadFile(binary)
	if !bytes.Equal(b, data) {
		t.Fatal("source executable changed")
	}
	if _, e := os.Stat(filepath.Join(automaticUpdatePlatformDir(root), u.Hash, "state.json")); e != nil {
		t.Fatal(e)
	}
	// An explicitly requested manual update shares the transaction engine, but
	// never turns the user's disabled automatic settings back on.
	blocked := filepath.Join(automaticUpdatePlatformDir(root), u.Hash, "blocked.json")
	if e = atomicWrite(blocked, []byte(`{"Schema":1,"Reason":"failed startup"}`)); e != nil {
		t.Fatal(e)
	}
	if _, _, e = readPreparedAutomaticUpdate(root); e == nil {
		t.Fatal("failed candidate could be reactivated automatically")
	}
	policy := defaultAutomaticUpdatePolicy()
	policy.Enabled = false
	policy.Download = false
	if e = saveAutomaticUpdatePolicy(root, policy); e != nil {
		t.Fatal(e)
	}
	manual, e := prepareVerifiedUpdate(context.Background(), root, u, true)
	if e != nil || !manual.Manual {
		t.Fatal("manual update unavailable with automation disabled", e)
	}
	if _, e = os.Stat(blocked + ".previous"); e != nil {
		t.Fatal("explicit retry lost its previous failure record", e)
	}
	policy, e = readAutomaticUpdatePolicy(root)
	if e != nil || policy.Enabled || policy.Download {
		t.Fatal("manual consent changed automatic settings", policy, e)
	}
	// Prepared metadata and bytes are sufficient offline, independent of the
	// network transport used during preparation.
	updateClient = &http.Client{Transport: updateMetadataTransport(func(*http.Request) (*http.Response, error) {
		t.Fatal("restart attempted network access")
		return nil, nil
	})}
	got, candidate, e := readPreparedAutomaticUpdate(root)
	if e != nil || got.Hash != u.Hash || candidate != path {
		t.Fatal(got, candidate, e)
	}
	if e = os.WriteFile(path, []byte("corrupt candidate"), 0700); e != nil {
		t.Fatal(e)
	}
	if _, _, e = readPreparedAutomaticUpdate(root); e == nil {
		t.Fatal("corrupt prepared update accepted")
	}
}

func TestAutomaticPreparationHonorsDisabledAndMissingStorage(t *testing.T) {
	root := t.TempDir()
	p := defaultAutomaticUpdatePolicy()
	p.Enabled = false
	if e := saveAutomaticUpdatePolicy(root, p); e != nil {
		t.Fatal(e)
	}
	if _, e := prepareAutomaticUpdate(context.Background(), root, nil); e == nil {
		t.Fatal("disabled policy ignored")
	}
	missing := filepath.Join(root, "unavailable USB")
	if _, e := prepareAutomaticUpdate(context.Background(), missing, nil); e == nil {
		t.Fatal("missing storage accepted")
	}
	if _, e := os.Stat(missing); !os.IsNotExist(e) {
		t.Fatal("missing drive recreated")
	}
}
func TestAutomaticPreparationRejectsDevelopmentBeforeCandidateWrite(t *testing.T) {
	root := t.TempDir()
	old := updateClient
	defer func() { updateClient = old }()
	u := &updateInfo{Version: "99.0.0", Tag: "v99.0.0", Asset: updateAsset(), Hash: strings.Repeat("a", 64), Size: 100}
	m := map[string]any{"Version": u.Version, "MemorySchema": memorySchema, "ConversationSchema": conversationSchema, "ConfigSchema": profileSchema, "UpdateProtocol": 1, "MemoryDeletionSchema": 2, "Channel": "development", "SourceCommit": strings.Repeat("b", 40), "Assets": map[string]any{platformKey(): map[string]any{"Asset": u.Asset, "Hash": u.Hash, "Size": u.Size}}}
	raw, _ := json.Marshal(m)
	updateClient = &http.Client{Transport: updateMetadataTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(raw))), Header: make(http.Header)}, nil
	})}
	if _, e := prepareAutomaticUpdate(context.Background(), root, u); e == nil {
		t.Fatal("development update accepted")
	}
	if _, e := os.Stat(filepath.Join(root, "automatic-updates")); !os.IsNotExist(e) {
		t.Fatal("unapproved candidate was written")
	}
}
