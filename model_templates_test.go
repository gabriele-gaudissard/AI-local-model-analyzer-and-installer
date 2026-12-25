package main

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ggufWithoutTemplateFixture() []byte {
	raw := ggufLayoutFixture(0, 0)
	return bytes.Replace(raw, []byte("tokenizer.chat_template"), []byte("tokenizer.null_template"), 1)
}
func TestModelTemplateJSONVariantsAndBounds(t *testing.T) {
	expected := "{% for m in messages %}{{ m['content'] }}\\n{% endfor %}"
	for _, value := range []any{expected, map[string]string{"default": expected, "tool_use": "other"}, []map[string]string{{"name": "default", "template": expected}, {"name": "tool_use", "template": "other"}}} {
		raw, _ := json.Marshal(map[string]any{"chat_template": value})
		got, e := templateFromTokenizerJSON(raw)
		if e != nil || got != expected {
			t.Fatal(got, e)
		}
	}
	for _, raw := range []string{`{"chat_template":{"a":"{{ messages }}","b":"{{ messages }}"}}`, `{"chat_template":[{"name":"a","template":"{{ messages }}"},{"name":"a","template":"duplicate"}]}`, `broken`} {
		if _, e := templateFromTokenizerJSON([]byte(raw)); e == nil {
			t.Fatal("ambiguous/invalid accepted", raw)
		}
	}
	for _, text := range []string{"", strings.Repeat("a", maxModelTemplate+1), "{{ messages }}\x00", "unrelated text"} {
		if _, e := checkedModelTemplate(text, "local", "x", "", "", ""); e == nil {
			t.Fatal("invalid accepted")
		}
	}
}
func TestGGUFNamedTemplateDefaultAndAmbiguity(t *testing.T) {
	for _, hasDefault := range []bool{false, true} {
		var b bytes.Buffer
		binary.Write(&b, binary.LittleEndian, []byte("GGUF"))
		binary.Write(&b, binary.LittleEndian, uint32(3))
		binary.Write(&b, binary.LittleEndian, uint64(0))
		binary.Write(&b, binary.LittleEndian, uint64(3))
		text := func(s string) { binary.Write(&b, binary.LittleEndian, uint64(len(s))); b.WriteString(s) }
		for _, kv := range [][2]string{{"general.architecture", "llama"}, {"tokenizer.chat_template.tool_use", "{{ messages }}"}, {map[bool]string{true: "tokenizer.chat_template.default", false: "tokenizer.chat_template.other"}[hasDefault], "{{ messages[0] }}"}} {
			text(kv[0])
			binary.Write(&b, binary.LittleEndian, uint32(8))
			text(kv[1])
		}
		m, _, e := readGGUFHeader(bytes.NewReader(b.Bytes()))
		if hasDefault && (e != nil || m.Template != "{{ messages[0] }}") {
			t.Fatal(m, e)
		}
		if !hasDefault && e == nil {
			t.Fatal("ambiguous GGUF templates accepted")
		}
	}
}
func TestLocalModelTemplateImportKeepsWeightsAndProvenance(t *testing.T) {
	defer temporaryPortable(t)()
	dir := t.TempDir()
	p := filepath.Join(dir, "Model é-日本語.gguf")
	raw := ggufWithoutTemplateFixture()
	os.WriteFile(p, raw, 0600)
	old := hfClient
	defer func() { hfClient = old }()
	hfClient = &http.Client{Transport: mockRT(func(*http.Request) (*http.Response, error) {
		t.Fatal("local import accessed network")
		return nil, fmt.Errorf("offline")
	})}
	if e := importLlama(context.Background(), p, "local-template:latest", func(string) {}); e == nil {
		t.Fatal("invented missing template")
	}
	template := "{% for message in messages %}{{ message['content'] }}{% endfor %}"
	config, _ := json.Marshal(map[string]string{"chat_template": template})
	os.WriteFile(filepath.Join(dir, "tokenizer_config.json"), config, 0600)
	if e := importLlama(context.Background(), p, "local-template:latest", func(string) {}); e != nil {
		t.Fatal(e)
	}
	m, e := findLlamaModel("local-template:latest")
	if e != nil || m.Template != template || m.TemplateHash != digest([]byte(template)) || m.TemplateOrigin != "local" || m.TemplateSourceHash != digest(config) || m.Hash != digest(raw) {
		t.Fatal(m, e)
	}
	args, e := runtimeModelTemplateArgs(m)
	if e != nil || len(args) != 3 || args[0] != "--jinja" || args[1] != "--chat-template-file" {
		t.Fatal(args, e)
	}
	got, e := os.ReadFile(args[2])
	if e != nil || string(got) != template {
		t.Fatal(string(got), e)
	}
	if !strings.HasPrefix(args[2], appDir()+string(os.PathSeparator)) {
		t.Fatal("template cache escaped portable")
	}
	os.WriteFile(args[2], []byte("corrupt cache"), 0600)
	if _, e = runtimeModelTemplateArgs(m); e != nil {
		t.Fatal(e)
	}
	got, _ = os.ReadFile(args[2])
	if string(got) != template {
		t.Fatal("cache not rebuilt from verified registry")
	}
	m.Template += "changed"
	if _, e = runtimeModelTemplateArgs(m); e == nil {
		t.Fatal("tampered template accepted")
	}
	got, _ = os.ReadFile(p)
	if !bytes.Equal(got, raw) {
		t.Fatal("user file changed")
	}
}
func TestRepositoryTemplatePinnedIntegrityAndExplicitQuantizationSource(t *testing.T) {
	old := hfClient
	defer func() { hfClient = old }()
	rev := strings.Repeat("a", 40)
	sourceRev := strings.Repeat("b", 40)
	text := "{{ messages }}"
	raw, _ := json.Marshal(map[string]string{"chat_template": text})
	sum := sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00", len(raw))), raw...))
	blob := hex.EncodeToString(sum[:])
	sourceCalls := 0
	hfClient = &http.Client{Transport: mockRT(func(r *http.Request) (*http.Response, error) {
		body := ""
		switch r.URL.Path {
		case "/api/models/test/quant/revision/" + rev:
			body = `{"sha":"` + rev + `","cardData":{"base_model":"test/source","base_model_relation":"quantized"}}`
		case "/api/models/test/source":
			sourceCalls++
			body = `{"sha":"` + sourceRev + `","siblings":[{"rfilename":"tokenizer_config.json","blobId":"` + blob + `"}]}`
		case "/test/source/resolve/" + sourceRev + "/tokenizer_config.json":
			body = string(raw)
		case "/api/models/test/finetune/revision/" + rev:
			body = `{"sha":"` + rev + `","cardData":{"base_model":"test/source","base_model_relation":"finetune"}}`
		default:
			t.Fatalf("unexpected source %s", r.URL.String())
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})}
	value, e := repositoryModelChatTemplate(context.Background(), "test/quant", rev, "model.gguf", true)
	if e != nil || value.Origin != "model-source" || value.Repository != "test/source" || value.Revision != sourceRev || value.Template != text || value.SourceHash != digest(raw) {
		t.Fatal(value, e)
	}
	if _, e = repositoryModelChatTemplate(context.Background(), "test/finetune", rev, "model.gguf", true); e == nil || sourceCalls != 1 {
		t.Fatal("borrowed unrelated base template", e, sourceCalls)
	}
	f := templateRepositoryFile{Name: "tokenizer_config.json", Blob: strings.Repeat("0", 40)}
	if _, e = downloadModelTemplateFile(context.Background(), "test/source", sourceRev, f); e == nil {
		t.Fatal("bad git blob accepted")
	}
}
func TestOfflineTemplateBundleAndPartialFailureScope(t *testing.T) {
	defer temporaryPortable(t)()
	atomicWrite(filepath.Join(appDir(), "backend.txt"), []byte("llama.cpp"))
	template := []byte("{{ messages }}")
	raw := ggufWithoutTemplateFixture()
	s := &session{}
	mux := http.NewServeMux()
	registerModelManager(mux, s)
	request := func(files []modelUploadFile, contents [][]byte) *httptest.ResponseRecorder {
		var b bytes.Buffer
		writer := multipart.NewWriter(&b)
		manifest, _ := writer.CreateFormField("manifest")
		json.NewEncoder(manifest).Encode(files)
		for i, f := range files {
			part, _ := writer.CreateFormFile("files", f.Name)
			part.Write(contents[i])
		}
		writer.Close()
		r := httptest.NewRequest("POST", "/api/model/upload-bundle", &b)
		r.Header.Set("Content-Type", writer.FormDataContentType())
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	files := []modelUploadFile{{"chat_template.jinja", int64(len(template))}, {"offline-é.gguf", int64(len(raw))}}
	w := request(files, [][]byte{template, raw})
	if !strings.Contains(w.Body.String(), `"ok":true`) {
		t.Fatal(w.Body.String())
	}
	m, e := findLlamaModel(modelImportName(files[1].Name))
	if e != nil || m.TemplateOrigin != "local" || m.Hash != digest(raw) {
		t.Fatal(m, e)
	}
	staged, _ := filepath.Glob(filepath.Join(appDir(), "downloads", "imports", "*", "*.gguf"))
	if len(staged) != 0 {
		t.Fatal("full staging weights duplicated", staged)
	}
	if e = validateModelUploadFiles([]modelUploadFile{{"../evil.gguf", 32}}); e == nil {
		t.Fatal("traversal accepted")
	}
	if e = validateModelUploadFiles([]modelUploadFile{{"one.gguf", 32}, {"two.gguf", 32}, {"chat_template.jinja", 32}}); e == nil {
		t.Fatal("ambiguous shared template accepted")
	}
	// First identity may complete but the second corrupt file must not erase it.
	one := ggufLayoutFixture(0, 0)
	two := []byte("corrupt GGUF")
	w = request([]modelUploadFile{{"first.gguf", int64(len(one))}, {"bad.gguf", int64(len(two))}}, [][]byte{one, two})
	if !strings.Contains(w.Body.String(), `"Added":["`+modelImportName("first.gguf")+`"]`) || len(llamaModels()) != 2 {
		t.Fatal(w.Body.String(), llamaModels())
	}
}
