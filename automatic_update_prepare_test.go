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
	m := map[string]any{"Version": u.Version, "MemorySchema": memorySchema, "ConversationSchema": conversationSchema, "ConfigSchema": profileSchema, "Channel": "stable", "SourceCommit": strings.Repeat("b", 40), "Assets": map[string]any{platformKey(): map[string]any{"Asset": u.Asset, "Hash": u.Hash, "Size": u.Size}}}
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
	path := filepath.Join(root, "automatic-updates", u.Hash, "candidate")
	if h, e := fileDigest(path); e != nil || h != u.Hash {
		t.Fatal(h, e)
	}
	b, _ := os.ReadFile(binary)
	if !bytes.Equal(b, data) {
		t.Fatal("source executable changed")
	}
	if _, e := os.Stat(filepath.Join(root, "automatic-updates", u.Hash, "state.json")); e != nil {
		t.Fatal(e)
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
	m := map[string]any{"Version": u.Version, "MemorySchema": memorySchema, "ConversationSchema": conversationSchema, "ConfigSchema": profileSchema, "Channel": "development", "SourceCommit": strings.Repeat("b", 40), "Assets": map[string]any{platformKey(): map[string]any{"Asset": u.Asset, "Hash": u.Hash, "Size": u.Size}}}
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
