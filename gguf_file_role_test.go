package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestGGUFRoleDoesNotConfuseRepositoryMTPWithDraftHead(t *testing.T) {
	for _, name := range []string{"mtp-Qwen3.8-35B-A3B-Distill-Q4_0.gguf", "mtp-Qwen3.8-35B-A3B-Distill-Q8_0.gguf", "mmproj-Q8_0.gguf", "components/MTP-head.gguf"} {
		if !auxiliaryGGUFFile(name) {
			t.Fatal("component offered as full model", name)
		}
	}
	for _, name := range []string{"Qwen3.8-35B-A3B-Distill.APEX-I-MiniPlus-V2.1-Abliterated.gguf", "Qwen3-MTP-4B-Q4_K_M.gguf", "普通模型-Q4_0.gguf"} {
		if auxiliaryGGUFFile(name) {
			t.Fatal("main model incorrectly excluded", name)
		}
	}
}

// Factual public repository file metadata, not model weights or an inference test.
func TestReportedRepositoryDoesNotAdvertiseDraftHeadsAsQuantizations(t *testing.T) {
	files := []HFFile{
		{"Qwen3.8-35B-A3B-Distill.APEX-I-MiniPlus-V2.1-Abliterated.gguf", 14658690144, "file"},
		{"mmproj-Q8_0.gguf", 614194720, "file"},
		{"mtp-Qwen3.8-35B-A3B-Distill-Q4_0.gguf", 1191151872, "file"},
		{"mtp-Qwen3.8-35B-A3B-Distill-Q8_0.gguf", 1990650112, "file"},
	}
	raw, _ := json.Marshal(files)
	before := hfClient
	defer func() { hfClient = before }()
	hfClient = &http.Client{Transport: updateMetadataTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(raw))), Header: make(http.Header)}, nil
	})}
	sizes, e := sizesFor(context.Background(), "IsValorum/Qwen3.8-35B-A3B-Distill-MTP-APEX-I-MiniPlus-V2.1-Abliterated-GGUF")
	if e != nil {
		t.Fatal(e)
	}
	if _, exists := sizes["Q4_0"]; exists {
		t.Fatal("MTP Q4_0 draft head advertised as main model")
	}
	if _, exists := sizes["Q8_0"]; exists {
		t.Fatal("MTP/projector Q8_0 advertised as main model")
	}
}
