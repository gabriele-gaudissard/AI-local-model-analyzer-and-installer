package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestModelDeletionSharedFilesAndUnrelatedData(t *testing.T) {
	defer temporaryPortable(t)()
	atomicWrite(filepath.Join(appDir(), "backend.txt"), []byte("llama.cpp"))
	ctx := context.Background()
	hash := strings.Repeat("a", 64)
	pHash := strings.Repeat("b", 64)
	a := ggufModel{Name: "selected", Hash: hash, File: hash + ".gguf", ProjectorHash: pHash, ProjectorFile: pHash + ".gguf"}
	b := a
	b.Name = "independent"
	saveLlamaModel(a)
	saveLlamaModel(b)
	atomicWrite(filepath.Join(appDir(), "gguf", a.File), []byte("shared weights"))
	atomicWrite(filepath.Join(appDir(), "gguf", a.ProjectorFile), []byte("shared projector"))
	sentinel := filepath.Join(appDir(), "history", "preserved")
	atomicWrite(sentinel, []byte("private chat"))
	if e := deleteLlamaModel(ctx, a.Name); e != nil {
		t.Fatal(e)
	}
	if _, e := findLlamaModel(a.Name); e == nil {
		t.Fatal("selected alias retained")
	}
	if _, e := findLlamaModel(b.Name); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{a.File, a.ProjectorFile} {
		if _, e := os.Stat(filepath.Join(appDir(), "gguf", p)); e != nil {
			t.Fatal("shared file lost", p, e)
		}
	}
	if e := deleteLlamaModel(ctx, b.Name); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{a.File, a.ProjectorFile} {
		if _, e := os.Stat(filepath.Join(appDir(), "gguf", p)); !os.IsNotExist(e) {
			t.Fatal("unshared file retained", p, e)
		}
	}
	if raw, _ := os.ReadFile(sentinel); string(raw) != "private chat" {
		t.Fatal("unrelated data changed")
	}
}
func TestModelDeletionCorruptRegistryFailsClosed(t *testing.T) {
	defer temporaryPortable(t)()
	hash := strings.Repeat("c", 64)
	m := ggufModel{Name: "selected", Hash: hash, File: hash + ".gguf"}
	saveLlamaModel(m)
	atomicWrite(filepath.Join(appDir(), "gguf", m.File), []byte("weights"))
	atomicWrite(filepath.Join(appDir(), "gguf", "corrupt.json"), []byte("{"))
	if e := deleteLlamaModel(context.Background(), m.Name); e == nil {
		t.Fatal("ignored invalid shared registry")
	}
	if _, e := findLlamaModel(m.Name); e != nil {
		t.Fatal("source removed before validation")
	}
}
func TestModelDeletionJournalResumesCleanup(t *testing.T) {
	defer temporaryPortable(t)()
	hash := strings.Repeat("d", 64)
	m := ggufModel{Name: "selected", Hash: hash, File: hash + ".gguf"}
	saveLlamaModel(m)
	target := filepath.Join(appDir(), "gguf", m.File)
	os.MkdirAll(target, 0700)
	os.WriteFile(filepath.Join(target, "unexpected"), []byte("preserve"), 0600)
	if e := deleteLlamaModel(context.Background(), m.Name); e == nil {
		t.Fatal("nonempty unexpected directory was removed")
	}
	if _, e := os.Stat(filepath.Join(target, "unexpected")); e != nil {
		t.Fatal(e)
	}
	os.Remove(filepath.Join(target, "unexpected"))
	os.Remove(target)
	atomicWrite(target, []byte("weights"))
	if e := deleteLlamaModel(context.Background(), m.Name); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(target); !os.IsNotExist(e) {
		t.Fatal(e)
	}
}
func TestModelDeletionConfirmationAndRevision(t *testing.T) {
	defer temporaryPortable(t)()
	atomicWrite(filepath.Join(appDir(), "backend.txt"), []byte("llama.cpp"))
	hash := strings.Repeat("e", 64)
	m := ggufModel{Name: "selected", Hash: hash, File: hash + ".gguf"}
	saveLlamaModel(m)
	atomicWrite(filepath.Join(appDir(), "gguf", m.File), []byte("weights"))
	s := &session{}
	mux := http.NewServeMux()
	registerModelDeletion(mux, s)
	for _, body := range []string{`{"Name":"selected"}`, `{"Name":"selected","Confirm":"selected","Revision":"changed"}`, `{"Name":"selected","Confirm":"selected","Backend":"ollama"}`} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("POST", "/api/model/delete", strings.NewReader(body)))
		if _, e := findLlamaModel(m.Name); e != nil {
			t.Fatal("unconfirmed or stale delete removed model", w.Body.String())
		}
	}
	info, e := modelDeleteDetails(context.Background(), m.Name)
	if e != nil {
		t.Fatal(e)
	}
	body, _ := json.Marshal(map[string]string{"Name": m.Name, "Confirm": m.Name, "Backend": "llama.cpp", "Revision": info.Revision})
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("POST", "/api/model/delete", strings.NewReader(string(body))))
	if !strings.Contains(w.Body.String(), `"ok":true`) {
		t.Fatal(w.Body.String())
	}
}

func TestLlamaChatCoexistsWithNativeAnalyzerRole(t *testing.T) {
	defer temporaryPortable(t)()
	old := applicationRole
	applicationRole = "chat"
	defer func() { applicationRole = old }()
	atomicWrite(filepath.Join(appDir(), "sessions", "analyzer.json"), mustJSON(instanceInfo{NativePID: 12345}))
	if e := releasePeerLlama(context.Background()); e != nil {
		t.Fatal("native Analyzer marker blocked Chat", e)
	}
}

func TestOllamaDeletionRequiresVerifiedAbsence(t *testing.T) {
	defer temporaryPortable(t)()
	oldEndpoint := engineURL()
	owner := brokerOwner
	brokerOwner = true
	defer func() { brokerOwner = owner; setEngineURL(oldEndpoint) }()
	var present, deleteOn atomic.Bool
	present.Store(true)
	var deletes atomic.Int32
	tag := "selected"
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			rows := []localModel{}
			if present.Load() {
				rows = append(rows, localModel{Name: tag, Digest: "revision", Size: 12})
			}
			json.NewEncoder(w).Encode(map[string]any{"models": rows})
		case "/api/ps":
			w.Write([]byte(`{"models":[]}`))
		case "/api/delete":
			deletes.Add(1)
			if deleteOn.Load() {
				present.Store(false)
			}
			w.Write([]byte(`{}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer mock.Close()
	setEngineURL(mock.URL)
	s := &session{cfg: Config{Model: tag}, hasConfig: true}
	mux := http.NewServeMux()
	registerModelDeletion(mux, s)
	call := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("POST", "/api/model/delete", strings.NewReader(`{"Name":"selected","Confirm":"selected","Backend":"ollama","Revision":"revision"}`)))
		return w
	}
	w := call()
	if deletes.Load() != 1 || strings.Contains(w.Body.String(), `"ok":true`) || !strings.Contains(w.Body.String(), `"partial":true`) {
		t.Fatal("claimed success for retained backend alias", w.Body.String(), deletes.Load())
	}
	if !s.hasConfig {
		t.Fatal("active model cleared without confirmed deletion")
	}
	deleteOn.Store(true)
	w = call()
	if deletes.Load() != 2 || !strings.Contains(w.Body.String(), `"ok":true`) || s.hasConfig {
		t.Fatal("confirmed backend deletion not applied", w.Body.String())
	}
}
