package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Structurally complete synthetic GGUF tensor, not a model/inference fixture.
func ggufLayoutFixture(kind uint32, split uint16) []byte {
	var b bytes.Buffer
	write := func(v any) {
		if e := binary.Write(&b, binary.LittleEndian, v); e != nil {
			panic(e)
		}
	}
	text := func(s string) { write(uint64(len(s))); b.WriteString(s) }
	b.WriteString("GGUF")
	write(uint32(3))
	write(uint64(1))
	write(uint64(3))
	text("general.architecture")
	write(uint32(8))
	text("llama")
	text("tokenizer.chat_template")
	write(uint32(8))
	text("{{ messages }}")
	text("split.count")
	write(uint32(2))
	write(split)
	text("test.weight")
	write(uint32(1))
	write(uint64(32))
	write(kind)
	write(uint64(0))
	for b.Len()%32 != 0 {
		b.WriteByte(0)
	}
	size := uint64(128)
	if layout, ok := ggufTensorLayouts[kind]; ok {
		size = 32 / layout[0] * layout[1]
	}
	b.Write(make([]byte, size))
	return b.Bytes()
}
func TestGGUFCompleteLayoutRejectsTruncationSplitAndUnknownQuant(t *testing.T) {
	p := filepath.Join(t.TempDir(), "model.gguf")
	for _, kind := range []uint32{0, 1, 2, 8, 9, 20, 39, 43} {
		raw := ggufLayoutFixture(kind, 0)
		os.WriteFile(p, raw, 0600)
		if _, e := inspectCompleteGGUF(p); e != nil {
			t.Fatal(kind, e)
		}
		os.WriteFile(p, raw[:len(raw)-1], 0600)
		if _, e := inspectCompleteGGUF(p); e == nil {
			t.Fatal("incomplete tensor accepted", kind)
		}
	}
	for _, raw := range [][]byte{ggufLayoutFixture(0, 2), ggufLayoutFixture(999, 0)} {
		os.WriteFile(p, raw, 0600)
		if _, e := inspectCompleteGGUF(p); e == nil {
			t.Fatal("unsupported layout accepted")
		}
	}
}
func TestModelUploadPreservesSettingsAndIndependentData(t *testing.T) {
	defer temporaryPortable(t)()
	atomicWrite(filepath.Join(appDir(), "backend.txt"), []byte("llama.cpp"))
	sentinels := []string{"config.json", "history/retained.sentinel", "memory/retained.sentinel", "profiles/retained.sentinel", "backend-models.json"}
	for _, p := range sentinels {
		atomicWrite(filepath.Join(appDir(), p), []byte("preserve exact original bytes"))
	}
	s := &session{}
	mux := http.NewServeMux()
	registerModelManager(mux, s)
	raw := ggufLayoutFixture(0, 0)
	filename := "Model with spaces-日本語.gguf"
	r := httptest.NewRequest("POST", "/api/model/upload?file="+url.QueryEscape(filename)+"&size="+strconv.Itoa(len(raw)), bytes.NewReader(raw))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	var result map[string]any
	if json.Unmarshal(w.Body.Bytes(), &result) != nil || result["ok"] != true {
		t.Fatal(w.Body.String())
	}
	m, e := findLlamaModel(modelImportName(filename))
	if e != nil || m.Hash != digest(raw) {
		t.Fatal(m, e)
	}
	for _, p := range sentinels {
		b, e := os.ReadFile(filepath.Join(appDir(), p))
		if e != nil || string(b) != "preserve exact original bytes" {
			t.Fatal("adding model changed independent data", p, e)
		}
	}
	// A truncated upload cannot become ready or replace existing weights.
	r = httptest.NewRequest("POST", "/api/model/upload?file=bad.gguf&size="+strconv.Itoa(len(raw)), bytes.NewReader(raw[:len(raw)-1]))
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if !strings.Contains(w.Body.String(), "error") || len(llamaModels()) != 1 {
		t.Fatal(w.Body.String(), llamaModels())
	}
}
func TestDiscoveryWaitsForCompleteStableFileDeduplicatesAndPreservesBackups(t *testing.T) {
	defer temporaryPortable(t)()
	atomicWrite(filepath.Join(appDir(), "backend.txt"), []byte("llama.cpp"))
	dir := filepath.Join(appDir(), "gguf")
	os.MkdirAll(dir, 0700)
	path := filepath.Join(dir, "user copied-日本語.gguf")
	now := time.Now()
	raw := ggufLayoutFixture(0, 0)
	os.WriteFile(path, raw[:len(raw)-1], 0600)
	os.Chtimes(path, now.Add(-time.Minute), now.Add(-time.Minute))
	d := &ggufDiscovery{}
	ctx := context.Background()
	if e := d.scan(ctx, now); e != nil {
		t.Fatal(e)
	}
	if e := d.scan(ctx, now.Add(6*time.Second)); e != nil {
		t.Fatal(e)
	}
	if len(llamaModels()) != 0 {
		t.Fatal("copy still incomplete registered")
	}
	os.WriteFile(path, raw, 0600)
	os.Chtimes(path, now.Add(-time.Second), now.Add(-time.Second))
	d.scan(ctx, now.Add(7*time.Second))
	d.scan(ctx, now.Add(13*time.Second))
	if len(llamaModels()) != 1 {
		t.Fatal("stable complete GGUF was not registered", d.view())
	}
	// A second physical copy is recognized, never a second logical alias.
	dupe := filepath.Join(dir, "another copy.gguf")
	os.WriteFile(dupe, raw, 0600)
	os.Chtimes(dupe, now, now)
	d.scan(ctx, now.Add(14*time.Second))
	d.scan(ctx, now.Add(20*time.Second))
	if len(llamaModels()) != 1 || d.view()[dupe].State != "Duplicate model" {
		t.Fatal(llamaModels(), d.view())
	}
	// Application-named retained weight backups are never rediscovered as aliases.
	backup := filepath.Join(dir, strings.Repeat("a", 64)+".gguf")
	os.WriteFile(backup, raw, 0600)
	d.scan(ctx, now.Add(time.Minute))
	if len(llamaModels()) != 1 {
		t.Fatal("retained backup reimported")
	}
}
func TestModelFileChoiceDoesNotHideCustomQuantizedMainFile(t *testing.T) {
	main := classifyModelFile(hubFileVersion{File: "Qwen3.8-MTP-APEX-I-MiniPlus.gguf", Size: 14658690144})
	if main.Compatibility != "Compatibility not verified" || !importName.MatchString(main.Name) {
		t.Fatal(main)
	}
	for _, f := range []string{"mtp-head-Q4_0.gguf", "mmproj-Q8_0.gguf", "large-00001-of-00002.gguf"} {
		if c := classifyModelFile(hubFileVersion{File: f}); c.Compatibility != "Incompatible" {
			t.Fatal(c)
		}
	}
	if modelImportName("模型.gguf") == modelImportName("别的模型.gguf") {
		t.Fatal("Unicode model identities collided")
	}
}

func TestInterruptedImportRecoveryAndScopedDeletion(t *testing.T) {
	defer temporaryPortable(t)()
	raw := ggufLayoutFixture(0, 0)
	hash := digest(raw)
	a := ggufModel{Name: "interrupted:latest", Hash: hash, File: hash + ".gguf", Size: int64(len(raw)), Architecture: "llama", Template: "{{ messages }}"}
	b := a
	b.Name = "independent:latest"
	if e := beginModelImport(a); e != nil {
		t.Fatal(e)
	}
	if e := beginModelImport(b); e != nil {
		t.Fatal(e)
	}
	atomicWrite(filepath.Join(appDir(), "gguf", a.File), raw)
	if e := recoverModelImports(context.Background()); e != nil {
		t.Fatal(e)
	}
	if len(llamaModels()) != 2 {
		t.Fatal("interrupted registry write not recovered", llamaModels())
	}
	for _, m := range []ggufModel{a, b} {
		if _, e := os.Stat(modelImportJournalPath(m.Name)); !os.IsNotExist(e) {
			t.Fatal("committed checkpoint retained", m.Name, e)
		}
	}
	// Independent pending identity sharing weights must survive selected deletion.
	c := a
	c.Name = "other-pending:latest"
	if e := beginModelImport(c); e != nil {
		t.Fatal(e)
	}
	if e := deleteLlamaModel(context.Background(), a.Name); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(modelImportJournalPath(c.Name)); e != nil {
		t.Fatal("unselected pending identity removed", e)
	}
	if e := recoverModelImports(context.Background()); e != nil {
		t.Fatal(e)
	}
	if _, e := findLlamaModel(a.Name); e == nil {
		t.Fatal("deleted selected identity recreated")
	}
	if _, e := findLlamaModel(b.Name); e != nil {
		t.Fatal(e)
	}
	if _, e := findLlamaModel(c.Name); e != nil {
		t.Fatal(e)
	}
}

func TestDeletingOnlyReadyAliasPreservesUnselectedPendingImportWeights(t *testing.T) {
	defer temporaryPortable(t)()
	raw := ggufLayoutFixture(0, 0)
	hash := digest(raw)
	a := ggufModel{Name: "ready:latest", Hash: hash, File: hash + ".gguf", Size: int64(len(raw)), Architecture: "llama", Template: "{{ messages }}"}
	atomicWrite(filepath.Join(appDir(), "gguf", a.File), raw)
	saveLlamaModel(a)
	b := a
	b.Name = "independent-pending:latest"
	if e := beginModelImport(b); e != nil {
		t.Fatal(e)
	}
	if e := deleteLlamaModel(context.Background(), a.Name); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(appDir(), "gguf", a.File)); e != nil {
		t.Fatal("unselected pending model lost shared weights", e)
	}
	if e := recoverModelImports(context.Background()); e != nil {
		t.Fatal(e)
	}
	if _, e := findLlamaModel(b.Name); e != nil {
		t.Fatal(e)
	}
}
