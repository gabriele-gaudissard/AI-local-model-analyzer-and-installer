package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestJSONErrorPreservesOriginalTechnicalDetail(t *testing.T) {
	w := httptest.NewRecorder()
	detail := "Ollama HTTP 500: detailed upstream cleanup failure"
	jsonOut(w, map[string]any{"error": localizedError(detail), "technical": detail, "partial": true})
	var v map[string]any
	if e := json.Unmarshal(w.Body.Bytes(), &v); e != nil {
		t.Fatal(e)
	}
	if v["technical"] != detail || v["partial"] != true {
		t.Fatal("partial operation diagnostics overwritten", v)
	}
}
