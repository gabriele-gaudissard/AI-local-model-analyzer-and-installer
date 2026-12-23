package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
 "sync/atomic"
	"time"
)

var modelName = "hf.co/mradermacher/Qwen3.5-9B-ultra-uncensored-heretic-v2-GGUF:Q5_K_M"

const baseURL = "http://127.0.0.1:11434"
var portableEndpoint atomic.Value
func setEngineURL(s string){portableEndpoint.Store(s)}
func engineURL()string{if v:=portableEndpoint.Load();v!=nil&&v.(string)!=""{return v.(string)};if isolatedStorageRoot()==""{return baseURL};return ""}

const installerURL = "https://ollama.com/download/OllamaSetup.exe"

type Options struct {
	NumCtx        int     `json:"num_ctx"`
	NumPredict    int     `json:"num_predict"`
	Temperature   float64 `json:"temperature"`
	TopP          float64 `json:"top_p"`
	TopK          int     `json:"top_k"`
	RepeatPenalty float64 `json:"repeat_penalty"`
	NumThread     int `json:"num_thread,omitempty"`
	NumGPU        *int    `json:"num_gpu,omitempty"`
}
type Config struct {
 Schema int `json:"schema,omitempty"`
	Model   string  `json:"model"`
	Use string `json:"use,omitempty"`
	Priority string `json:"priority,omitempty"`
	Think   bool    `json:"think"`
	ThinkKnown bool `json:"think_known,omitempty"`
	ThinkSupported bool `json:"think_supported,omitempty"`
	Vision bool `json:"vision,omitempty"`
	Options Options `json:"options"`
}

func defaults() Config {
	return Config{Schema:profileSchema,Model: modelName, Options: Options{NumCtx: 4096, NumPredict: 2048, Temperature: 0.6, TopP: 0.95, TopK: 40, RepeatPenalty: 1.05}}
}

var edition = "laptop"

func universal() bool { return edition == "universal" }
func appDir() string {
 if bootstrapRoot!=""{return bootstrapRoot}
 if isPortable(){return filepath.Join(portableRoot,"data")}
 return hostAppDir()
}
func hostAppDir() string {
	name := "LocalAI-Laptop"
	if universal() {
		name = "LocalAI-Universal"
	}
	if root := os.Getenv("LOCALAPPDATA"); root != "" { return filepath.Join(root, name) }
	root, err := os.UserConfigDir()
	if err != nil { root = os.TempDir() }
	if runtime.GOOS == "darwin" || runtime.GOOS == "linux" { return filepath.Join(root, name) }
	return filepath.Join(root, name)
}
func configPath() string { return filepath.Join(appDir(), "config.json") }
func loadConfig() Config {
	if c,e:=readSavedConfig();e==nil{return c};return defaults()
}
func saveConfig(c Config) error {
 c.Schema=profileSchema
	if e:=storeRecommended(c);e!=nil{return e};if e:=storeProfile(c);e!=nil{return e};return writeVersionedProfile(configPath(),c)
}

var localClient = &http.Client{CheckRedirect:func(req *http.Request, via []*http.Request)error{return http.ErrUseLastResponse},Transport: &http.Transport{Proxy: nil, DialContext: (&net.Dialer{Timeout: 5 * time.Second}).DialContext, ResponseHeaderTimeout: 2 * time.Minute, IdleConnTimeout: 90 * time.Second}}

func api(ctx context.Context, method, path string, payload any) (*http.Response, error) {
	if isPortable(){if e:=verifyPortablePresence();e!=nil{return nil,e}}
 if backendName()=="llama.cpp"{return llamaAPI(ctx,method,path,payload)}
 if isPortable()&&engineURL()==""{return nil,fmt.Errorf("Portable runtime is not responding")}
 if e:=checkPortableLease(ctx);e!=nil{return nil,e}
 var body io.Reader
	if payload != nil {
		b, e := json.Marshal(payload)
		if e != nil {
			return nil, e
		}
		body = bytes.NewReader(b)
	}
	req, e := http.NewRequestWithContext(ctx, method, engineURL()+path, body)
	if e != nil {
		return nil, e
	}
	req.Header.Set("Content-Type", "application/json")
	r, e := localClient.Do(req)
	if e != nil {
		return nil, e
	}
	if r.StatusCode >= 300 {
		defer r.Body.Close()
		b, _ := io.ReadAll(io.LimitReader(r.Body, 32768))
		return nil, &httpStatusError{r.StatusCode,strings.TrimSpace(string(b))}
	}
	return r, nil
}
func ready() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	r, e := api(ctx, "GET", "/api/version", nil)
	if e != nil {
		return false
	}
	defer r.Body.Close()
	var v struct{ Version string }
	return json.NewDecoder(r.Body).Decode(&v) == nil && v.Version != ""
}
func installed(ctx context.Context) bool {
	c, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	r, e := api(c, "POST", "/api/show", map[string]string{"model": modelName})
	if e != nil {
		return false
	}
	r.Body.Close()
	return true
}

type PullEvent struct {
	Status    string `json:"status"`
	Digest    string `json:"digest"`
	Total     int64  `json:"total"`
	Completed int64  `json:"completed"`
	Error     string `json:"error"`
}

func pull(ctx context.Context, onEvent func(PullEvent)) error {
	r, e := api(ctx, "POST", "/api/pull", map[string]any{"model": modelName, "stream": true})
	if e != nil {
		return e
	}
	defer r.Body.Close()
	d := json.NewDecoder(bufio.NewReader(r.Body))
	for {
		var p PullEvent
		e = d.Decode(&p)
		if e == io.EOF {
			return errPullInterrupted
		}
		if e != nil {
			return e
		}
		if p.Error != "" {
			return fmt.Errorf("%s", p.Error)
		}
		onEvent(p)
		if p.Status == "success" {
			return nil
		}
	}
}

type Message struct {
	Role     string `json:"role"`
	Content  string `json:"content"`
	Thinking string `json:"thinking,omitempty"`
	Images []string `json:"images,omitempty"`
}
type ChatEvent struct {
 Warning string `json:"warning,omitempty"`
	Message      Message `json:"message"`
	Done         bool    `json:"done"`
	Error        string  `json:"error"`
	EvalCount    int64   `json:"eval_count"`
	EvalDuration int64   `json:"eval_duration"`
}

func chat(ctx context.Context, c Config, m []Message, onEvent func(ChatEvent)) error {
	prepared,e:=prepareMessages(c,m);if e!=nil{return e};if backendName()=="llama.cpp"{return llamaChat(ctx,c,prepared,onEvent)}
	payload := map[string]any{"model": c.Model, "messages": prepared, "stream": true, "options": c.Options, "keep_alive": "5m"}
	if supportsThinking(c) {
		payload["think"] = c.Think
	}
	r, e := api(ctx, "POST", "/api/chat", payload)
	if e != nil {
		return e
	}
	defer r.Body.Close()
	d := json.NewDecoder(bufio.NewReader(r.Body))
	for {
		var v ChatEvent
		e = d.Decode(&v)
		if e == io.EOF {
			return fmt.Errorf("risposta interrotta prima della conclusione")
		}
		if e != nil {
			return e
		}
		if v.Error != "" {
			return fmt.Errorf("%s", v.Error)
		}
		onEvent(v)
		if v.Done {
			return nil
		}
	}
}
func bytesText(n int64) string {
	if n >= 1000000000 {
		return fmt.Sprintf("%.2f GB", float64(n)/1e9)
	}
	if n >= 1000000 {
		return fmt.Sprintf("%.1f MB", float64(n)/1e6)
	}
	return fmt.Sprintf("%.0f KB", float64(n)/1e3)
}
func pct(n, total int64) int {
	if total <= 0 || n <= 0 {
		return 0
	}
	if n >= total {
		return 100
	}
	return int(float64(n) / float64(total) * 100)
}
func elapsed(d time.Duration) string {
	s := int(d.Seconds())
	if s < 0 {
		s = 0
	}
	return fmt.Sprintf("%02d:%02d:%02d", s/3600, (s/60)%60, s%60)
}

func modelSupportsThink(tag string) bool {
	for _, m := range allModels() {
		if strings.HasPrefix(tag, "hf.co/"+m.Repo+":") {
			return m.Think
		}
	}
	return false
}
