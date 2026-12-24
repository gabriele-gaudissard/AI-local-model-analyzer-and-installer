package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAutomaticUpdateSettingsSharedAndExplicitDisable(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	root := appDir()
	if e := os.MkdirAll(root, 0700); e != nil {
		t.Fatal(e)
	}
	mux := http.NewServeMux()
	registerAutomaticUpdates(mux, &session{}, root)
	request := func(body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/update/settings", strings.NewReader(body))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	w := request(`{}`)
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	var response struct {
		Policy           automaticUpdatePolicy
		State            automaticUpdateCheckState
		InstalledVersion string
	}
	if e := json.Unmarshal(w.Body.Bytes(), &response); e != nil || !response.Policy.Enabled || response.InstalledVersion != appVersion {
		t.Fatal(response, e)
	}
	if _, e := os.Stat(filepath.Join(root, "automatic-updates.json")); !os.IsNotExist(e) {
		t.Fatal("status read created policy")
	}
	p := response.Policy
	p.Enabled = false
	p.Download = false
	b, _ := json.Marshal(map[string]any{"Policy": p})
	w = request(string(b))
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	// A distinct role reads the same persisted choice, rather than resetting it.
	other := http.NewServeMux()
	registerAutomaticUpdates(other, &session{}, root)
	w = httptest.NewRecorder()
	other.ServeHTTP(w, httptest.NewRequest("POST", "/api/update/settings", strings.NewReader(`{}`)))
	json.Unmarshal(w.Body.Bytes(), &response)
	if response.Policy.Enabled || response.Policy.Download {
		t.Fatal("explicit choice lost across roles")
	}
	p.Apply = "idle"
	b, _ = json.Marshal(map[string]any{"Policy": p})
	w = request(string(b))
	if w.Code == 200 {
		t.Fatal("unimplemented activation accepted")
	}
}

func TestAutomaticUpdateStatusDoesNotExposeRawError(t *testing.T) {
	root := t.TempDir()
	state := automaticUpdateCheckState{Schema: 1, Phase: "error", Error: "private filesystem detail"}
	b, _ := json.Marshal(state)
	if e := atomicWrite(filepath.Join(root, "automatic-update-check.json"), b); e != nil {
		t.Fatal(e)
	}
	mux := http.NewServeMux()
	registerAutomaticUpdates(mux, &session{}, root)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("POST", "/api/update/settings", strings.NewReader(`{}`)))
	var response struct {
		State     automaticUpdateCheckState
		Technical string
	}
	json.Unmarshal(w.Body.Bytes(), &response)
	if response.State.Error != "" || response.Technical != state.Error {
		t.Fatal(response)
	}
}
