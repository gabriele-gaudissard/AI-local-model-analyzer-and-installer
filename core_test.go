package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

type mockRT func(*http.Request) (*http.Response, error)

func (f mockRT) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func stub(t *testing.T, status int, body string, check func(*http.Request)) {
	t.Helper()
	orig := localClient
	localClient = &http.Client{Transport: mockRT(func(r *http.Request) (*http.Response, error) {
		if check != nil {
			check(r)
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header), Request: r}, nil
	})}
	t.Cleanup(func() { localClient = orig })
}
func TestPull(t *testing.T) {
	stub(t, 200, "{\"status\":\"pulling\",\"digest\":\"sha256:example\",\"total\":100,\"completed\":42}\n{\"status\":\"success\"}\n", func(r *http.Request) {
		if r.URL.Path != "/api/pull" {
			t.Fatal(r.URL)
		}
		var m map[string]any
		json.NewDecoder(r.Body).Decode(&m)
		if m["model"] != modelName || m["stream"] != true {
			t.Fatal(m)
		}
	})
	count := 0
	if err := pull(context.Background(), func(p PullEvent) {
		count++
		if count == 1 && pct(p.Completed, p.Total) != 42 {
			t.Fatal(p)
		}
	}); err != nil || count != 2 {
		t.Fatal(err, count)
	}
}
func TestPullIncomplete(t *testing.T) {
	stub(t, 200, "{\"status\":\"pulling\"}\n", nil)
	if pull(context.Background(), func(PullEvent) {}) == nil {
		t.Fatal("false success")
	}
}
func TestPullError(t *testing.T) {
	stub(t, 200, "{\"error\":\"network error\"}\n", nil)
	if err := pull(context.Background(), func(PullEvent) {}); err == nil || !strings.Contains(err.Error(), "network error") {
		t.Fatal(err)
	}
}
func TestChat(t *testing.T) {
	stub(t, 200, "{\"message\":{\"content\":\"Ciao \"}}\n{\"message\":{\"content\":\"amico\"},\"done\":true,\"eval_count\":10,\"eval_duration\":1000000000}\n", func(r *http.Request) {
		if r.URL.Path != "/api/chat" {
			t.Fatal(r.URL)
		}
		var p struct {
			Model    string
			Think    bool
			Stream   bool
			Options  Options
			Messages []Message
		}
		if json.NewDecoder(r.Body).Decode(&p) != nil || p.Model != modelName || p.Think || !p.Stream || p.Options.NumCtx != 4096 || p.Options.NumPredict != 2048 || len(p.Messages) != 1 {
			t.Fatalf("bad payload %+v", p)
		}
	})
	var text string
	if err := chat(context.Background(), defaults(), []Message{{Role: "user", Content: "Ciao"}}, func(v ChatEvent) { text += v.Message.Content }); err != nil || text != "Ciao amico" {
		t.Fatal(err, text)
	}
}
func TestChatInterrupted(t *testing.T) {
	stub(t, 200, "{\"message\":{\"content\":\"Ciao\"}}\n", nil)
	if chat(context.Background(), defaults(), nil, func(ChatEvent) {}) == nil {
		t.Fatal("false success")
	}
}
func TestInstalled(t *testing.T) {
	stub(t, 404, `{"error":"not found"}`, nil)
	if installed(context.Background()) {
		t.Fatal("false installed")
	}
}
func TestConfig(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	if err := os.MkdirAll(appDir(), 0755); err != nil {
		t.Fatal(err)
	}
	c := defaults()
	if err := saveConfig(c); err != nil {
		t.Fatal(err)
	}
	got := loadConfig()
	if got != c {
		t.Fatal(got)
	}
}
