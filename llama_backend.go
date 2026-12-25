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
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const llamaVersion = "b13698"

func llamaRuntimeVersion() string {
	if platformKey() == "darwin-amd64" {
		return "b13170"
	}
	if v := runtimePinOverride.Load(); v != nil && v.(string) != "" {
		return v.(string)
	}
	return installedLlamaRuntimeVersion(appDir())
}

type llamaAsset struct {
	Name, Hash string
	Size       int64
}

func llamaDistribution() (llamaAsset, error) {
	if llamaRuntimeVersion() == "b13636" {
		return legacyLlamaDistribution()
	}
	switch platformKey() {
	case "darwin-amd64":
		return llamaAsset{"llama-b13170-bin-macos-x64.tar.gz", "4cf88a6ee9c217901d6e7c574f6299acb85839a81bb8ea35678387f8bae35ddb", 12864531}, nil
	case "windows-amd64":
		return llamaAsset{"llama-b13698-bin-win-cpu-x64.zip", "6c470e303e79f2c0038baefba96fba96baaab02c9115d5c61cf5b750b2bdc1ab", 27777777}, nil
	case "linux-amd64":
		return llamaAsset{"llama-b13698-bin-ubuntu-x64.tar.gz", "1e44d9ab20296f5b1c0cd0daa7afae60a5bb2532714c21445812914e0ddb4852", 24821815}, nil
	case "linux-arm64":
		return llamaAsset{"llama-b13698-bin-ubuntu-arm64.tar.gz", "17de89efdf423411baf57ece4661eb9ee63e19fedb120f213608f86a2388bf8a", 20257718}, nil
	case "darwin-arm64":
		return llamaAsset{"llama-b13698-bin-macos-arm64.tar.gz", "d144adfb2f1e3d5854db659e43c958ee292e79e365831a5c3493d51d09a3d126", 17912156}, nil
	}
	return llamaAsset{}, fmt.Errorf("Integrated llama.cpp runtime unavailable for %s", platformKey())
}
func backendName() string {
	if b, e := os.ReadFile(filepath.Join(appDir(), "backend.txt")); e == nil && string(b) == "llama.cpp" {
		return "llama.cpp"
	}
	return "ollama"
}
func llamaDir() string {
	return filepath.Join(appDir(), "runtime", "llama.cpp", platformKey(), llamaRuntimeVersion())
}
func provisionLlama(ctx context.Context, report func(int64, int64)) (string, error) {
	return provisionLlamaAt(ctx, appDir(), report)
}
func provisionLlamaAt(ctx context.Context, dataRoot string, report func(int64, int64)) (string, error) {
	return provisionLlamaAtWithRepair(ctx, dataRoot, report, false)
}
func provisionLlamaAtWithRepair(ctx context.Context, dataRoot string, report func(int64, int64), force bool) (string, error) {
	cpu, e := provisionLlamaModeVerified(ctx, dataRoot, "cpu", report, force)
	if e != nil {
		return "", e
	}
	mode := desiredAcceleration()
	if mode == "cpu" {
		return cpu, nil
	}
	q, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	accelerated, e := provisionLlamaModeVerified(q, dataRoot, mode, report, force)
	if e == nil {
		return accelerated, nil
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	failedAcceleration.Store(mode, true)
	llamaStatusValue.Store(llamaStatus{Device: "CPU", Warning: "GPU runtime unavailable; CPU fallback is active"})
	return cpu, nil
}
func provisionLlamaMode(ctx context.Context, dataRoot, mode string, report func(int64, int64)) (string, error) {
	return provisionLlamaModeVerified(ctx, dataRoot, mode, report, false)
}
func provisionLlamaModeVerified(ctx context.Context, dataRoot, mode string, report func(int64, int64), force bool) (string, error) {
	if e := writeLlamaNotices(dataRoot); e != nil {
		return "", e
	}
	exe := "llama-server"
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	marker := filepath.Join(filepath.Join(dataRoot, "runtime", "llama.cpp", platformKey(), llamaRuntimeVersion()+"-"+mode), "verified.json")
	if raw, e := os.ReadFile(marker); !force && e == nil {
		var path string
		if json.Unmarshal(raw, &path) == nil {
			p, _, e := regularBelow(filepath.Dir(marker), path)
			if e == nil {
				if e = runtimeBinaryCompatible(p); e == nil {
					if e = ensureLlamaDependencies(ctx, dataRoot, p, report); e != nil {
						return "", e
					}
					if e = ensureRuntimeSignatureRecorded(p); e != nil {
						return "", e
					}
					return p, nil
				}
			}
		}
	}
	asset, e := llamaDistributionMode(mode)
	if e != nil {
		return "", e
	}
	archive := filepath.Join(dataRoot, "cache", asset.Name)
	if e = downloadVerified(ctx, "https://github.com/ggml-org/llama.cpp/releases/download/"+llamaRuntimeVersion()+"/"+asset.Name, archive, asset.Hash, asset.Size, report); e != nil {
		return "", e
	}
	stage := filepath.Join(dataRoot, "runtime", "llama.cpp", platformKey(), llamaRuntimeVersion()+"-"+mode) + ".stage"
	_ = os.RemoveAll(stage)
	if e = extractRuntime(archive, stage); e != nil {
		return "", e
	}
	var found string
	e = filepath.WalkDir(stage, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Name() == exe {
			found, _ = filepath.Rel(stage, p)
		}
		return nil
	})
	if e != nil || found == "" {
		return "", fmt.Errorf("llama-server executable missing")
	}
	if e = ensureLlamaDependencies(ctx, dataRoot, filepath.Join(stage, found), report); e != nil {
		return "", e
	}
	if e = os.MkdirAll(filepath.Dir(filepath.Join(dataRoot, "runtime", "llama.cpp", platformKey(), llamaRuntimeVersion()+"-"+mode)), 0700); e != nil {
		return "", e
	}
	if e = promoteRuntime(stage, filepath.Join(dataRoot, "runtime", "llama.cpp", platformKey(), llamaRuntimeVersion()+"-"+mode)); e != nil {
		return "", e
	}
	if e = runtimeBinaryCompatible(filepath.Join(filepath.Dir(marker), found)); e != nil {
		return "", e
	}
	if e = recordRuntimeSignature(filepath.Join(filepath.Dir(marker), found)); e != nil {
		return "", e
	}
	raw, _ := json.Marshal(found)
	if e = atomicWrite(marker, raw); e != nil {
		return "", e
	}
	return filepath.Join(filepath.Join(dataRoot, "runtime", "llama.cpp", platformKey(), llamaRuntimeVersion()+"-"+mode), found), nil
}

type ggufModel struct {
	TemplateOrigin, TemplateFile, TemplateRepository, TemplateRevision, TemplateHash, TemplateSourceHash, TemplateFormat string `json:",omitempty"`
	Name, File, Hash                                                                                                     string
	Size                                                                                                                 int64
	Architecture, Template, ProjectorFile, ProjectorHash, SourceRepo, SourceRevision, SourceFile                         string
	Context, Embedding                                                                                                   uint64
	Quant                                                                                                                uint32
}

func llamaModels() []ggufModel {
	out := []ggufModel{}
	entries, _ := os.ReadDir(filepath.Join(appDir(), "gguf"))
	for _, f := range entries {
		if !strings.HasSuffix(f.Name(), ".json") {
			continue
		}
		b, e := os.ReadFile(filepath.Join(appDir(), "gguf", f.Name()))
		if e != nil {
			continue
		}
		var m ggufModel
		if json.Unmarshal(b, &m) == nil && (importName.MatchString(m.Name) || validModelTag(m.Name)) && hashPattern.MatchString(m.Hash) && m.File == m.Hash+".gguf" && (m.ProjectorFile == "" || hashPattern.MatchString(m.ProjectorHash) && m.ProjectorFile == m.ProjectorHash+".gguf") {
			if m.Architecture == "" {
				if meta, e := inspectGGUF(filepath.Join(appDir(), "gguf", m.File)); e == nil {
					m.Architecture = meta.Architecture
					m.Template = meta.Template
					m.Context = meta.Context
					m.Embedding = meta.Embedding
					m.Quant = meta.Quant
				}
			}
			out = append(out, m)
		}
	}
	return out
}
func importLlama(ctx context.Context, path, name string, report func(string), provided ...modelChatTemplate) error {
	if auxiliaryGGUFFile(path) {
		return fmt.Errorf("This GGUF is an auxiliary MTP head or projector. Select the main model file instead.")
	}
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), ".gguf") || !importName.MatchString(name) && !validModelTag(name) {
		return fmt.Errorf("Invalid GGUF path or model name.")
	}
	if !strings.Contains(name, ":") {
		name += ":latest"
	}
	before, e := os.Stat(path)
	if e != nil {
		return e
	}
	if !before.Mode().IsRegular() {
		return fmt.Errorf("Invalid GGUF file.")
	}
	meta, e := inspectCompleteGGUF(path)
	if e != nil {
		return e
	}
	if e = validateLlamaArchitecture(meta); e != nil {
		return e
	}
	if meta.Architecture == "clip" || meta.Architecture == "siglip" {
		return fmt.Errorf("Import this file as a multimodal projector, not a language model")
	}
	var modelTemplate modelChatTemplate
	if meta.Template != "" {
		modelTemplate, e = checkedModelTemplate(meta.Template, "gguf", "tokenizer.chat_template", "", "", "")
	} else if len(provided) > 0 && provided[0].Template != "" {
		modelTemplate = provided[0]
		var checked modelChatTemplate
		checked, e = checkedModelTemplate(modelTemplate.Template, modelTemplate.Origin, modelTemplate.File, modelTemplate.Repository, modelTemplate.Revision, modelTemplate.SourceHash)
		if e == nil {
			modelTemplate = checked
		}
	} else {
		modelTemplate, e = localModelChatTemplate(path, meta)
	}
	if e != nil {
		return e
	}
	meta.Template = modelTemplate.Template
	if modelTemplate.Origin != "gguf" {
		report("Integrating the model-provided chat template")
	}

	report("Verifying model")
	hash, e := fullDigest(ctx, path)
	if e != nil {
		return e
	}
	after, e := os.Stat(path)
	if e != nil {
		return e
	}
	if !os.SameFile(before, after) || before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
		return fmt.Errorf("Model file changed during verification. Wait for copying to finish.")
	}
	existing, found := findLlamaModel(name)
	if found == nil && existing.Hash != hash {
		return fmt.Errorf("Model already installed; use the verified model update control")
	}
	m := ggufModel{Name: name, File: hash + ".gguf", Hash: hash, Size: before.Size(), Architecture: meta.Architecture, Template: meta.Template, Context: meta.Context, Embedding: meta.Embedding, Quant: meta.Quant}
	applyModelChatTemplate(&m, modelTemplate)
	if found != nil {
		registry := filepath.Join(appDir(), "gguf", digest([]byte(name))+".json")
		if _, e = os.Lstat(registry); e == nil {
			return fmt.Errorf("Invalid GGUF model registry")
		} else if !os.IsNotExist(e) {
			return e
		}
		if e = beginModelImport(m); e != nil {
			return e
		}
	}
	dest := filepath.Join(appDir(), "gguf", hash+".gguf")
	if _, e = os.Lstat(dest); os.IsNotExist(e) {
		if movableModelStage(path, hash) {
			if e = os.MkdirAll(filepath.Dir(dest), 0700); e == nil {
				e = os.Rename(path, dest)
			}
			if e != nil {
				return e
			}
		} else if e = copyVerified(ctx, path, dest, func(int64) {}); e != nil {
			return e
		}
	} else if e != nil {
		return e
	}
	if _, _, e = regularBelow(filepath.Dir(dest), filepath.Base(dest)); e != nil {
		return e
	}
	h, e := fullDigest(ctx, dest)
	if e != nil || h != hash {
		return fmt.Errorf("Model integrity verification failed")
	}
	if found == nil {
		if existing.Template == "" {
			if e = atomicWrite(filepath.Join(appDir(), "model-backups", digest([]byte(name))+"-"+existing.Hash+".json"), mustJSON(existing)); e != nil {
				return e
			}
			applyModelChatTemplate(&existing, modelTemplate)
			return saveLlamaModel(existing)
		}
		return nil
	} // Restore missing weights without replacing provenance/settings.
	if e = saveLlamaModel(m); e != nil {
		return e
	}
	return finishModelImport(name)
}

var llamaMu sync.Mutex
var llamaProcess *exec.Cmd
var llamaTree *processTree
var llamaDone chan struct{}
var llamaEndpoint, llamaKey, llamaLoaded, llamaSignature string

func stopLlamaLocked() {
	if llamaProcess != nil {
		select {
		case <-llamaDone:
			llamaTree.closeAfterExit()
		default:
			llamaTree.stop()
			_ = llamaProcess.Process.Kill()
			<-llamaDone
		}
		llamaProcess = nil
		llamaEndpoint = ""
		llamaLoaded = ""
		llamaSignature = ""
		llamaStatusValue.Store(llamaStatus{Device: "CPU"})
	}
}
func stopLlama() { llamaMu.Lock(); defer llamaMu.Unlock(); stopLlamaLocked() }
func startLlama(ctx context.Context, c Config) error {
	if e := releasePeerLlama(ctx); e != nil {
		return e
	}
	model, e := findLlamaModel(c.Model)
	if e != nil {
		return e
	}
	mode := desiredAcceleration()
	fallbackWarning := ""
	if c.Options.NumGPU != nil && *c.Options.NumGPU == 0 {
		mode = "cpu"
	} else if _, failed := failedAcceleration.Load(mode); failed {
		zero := 0
		c.Options.NumGPU = &zero
		mode = "cpu"
		fallbackWarning = "GPU startup failed; CPU fallback is active"
	}
	signature := digest(mustJSON(struct {
		Model   ggufModel
		Options Options
		Mode    string
	}{model, c.Options, mode}))
	if llamaProcess != nil && llamaLoaded == c.Model && llamaSignature == signature {
		select {
		case <-llamaDone:
			stopLlamaLocked()
		default:
			return nil
		}
	}
	stopLlamaLocked()
	q, cancel := context.WithTimeout(ctx, 30*time.Second)
	exe, e := provisionLlamaMode(q, appDir(), mode, func(int64, int64) {})
	cancel()
	if e != nil {
		if mode != "cpu" {
			failedAcceleration.Store(mode, true)
			zero := 0
			c.Options.NumGPU = &zero
			e = startLlama(ctx, c)
			if e == nil {
				status := integratedStatus()
				status.Warning = "GPU runtime unavailable; CPU fallback is active"
				llamaStatusValue.Store(status)
			}
			return e
		}
		return e
	}
	path := filepath.Join(appDir(), "gguf", model.File)
	if _, _, e = regularBelow(filepath.Dir(path), filepath.Base(path)); e != nil {
		return e
	}
	if h, e := fullDigest(ctx, path); e != nil || h != model.Hash {
		return fmt.Errorf("Model integrity verification failed")
	}
	if model.Context > 0 && uint64(c.Options.NumCtx) > model.Context {
		c.Options.NumCtx = int(model.Context)
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	key, e := newConversationID()
	if e != nil {
		return e
	}
	cmd := exec.Command(exe, "--model", path, "--host", "127.0.0.1", "--port", fmt.Sprint(port), "--api-key", key, "--ctx-size", fmt.Sprint(c.Options.NumCtx), "--n-gpu-layers", map[bool]string{true: "0", false: "auto"}[mode == "cpu"], "--no-webui")
	templateArgs, e := runtimeModelTemplateArgs(model)
	if e != nil {
		return e
	}
	cmd.Args = append(cmd.Args, templateArgs...)
	if c.Options.NumThread > 0 {
		cmd.Args = append(cmd.Args, "--threads", fmt.Sprint(c.Options.NumThread))
	}
	if model.ProjectorFile != "" {
		p := filepath.Join(appDir(), "gguf", model.ProjectorFile)
		if got, e := fullDigest(ctx, p); e != nil || got != model.ProjectorHash {
			return fmt.Errorf("Multimodal projector integrity verification failed")
		}
		cmd.Args = append(cmd.Args, "--mmproj", p)
		if mode == "cpu" {
			cmd.Args = append(cmd.Args, "--mmproj-device", "none")
		}
	}
	logs := &llamaLogCapture{}
	cmd.Stdout = logs
	cmd.Stderr = logs
	configureOwnedProcess(cmd)
	cmd.Dir = filepath.Dir(exe)
	temp := filepath.Join(appDir(), "temp")
	if e = os.MkdirAll(temp, 0700); e != nil {
		return e
	}
	for _, dir := range []string{filepath.Join(appDir(), "runtime-home", "AppData", "Local"), filepath.Join(appDir(), "runtime-home", "AppData", "Roaming"), filepath.Join(appDir(), "cache", "cuda"), filepath.Join(appDir(), "cache", "mesa")} {
		if e = os.MkdirAll(dir, 0700); e != nil {
			return e
		}
	}
	cmd.Env = childEnv(map[string]string{"TMPDIR": temp, "TEMP": temp, "TMP": temp, "XDG_CACHE_HOME": filepath.Join(appDir(), "cache"), "HOME": filepath.Join(appDir(), "runtime-home"), "USERPROFILE": filepath.Join(appDir(), "runtime-home"), "LOCALAPPDATA": filepath.Join(appDir(), "runtime-home", "AppData", "Local"), "APPDATA": filepath.Join(appDir(), "runtime-home", "AppData", "Roaming"), "XDG_CONFIG_HOME": filepath.Join(appDir(), "runtime-home"), "XDG_DATA_HOME": filepath.Join(appDir(), "runtime-home"), "XDG_STATE_HOME": filepath.Join(appDir(), "runtime-home"), "CUDA_CACHE_PATH": filepath.Join(appDir(), "cache", "cuda"), "MESA_SHADER_CACHE_DIR": filepath.Join(appDir(), "cache", "mesa")})
	tree, e := startGuardedRuntime(cmd)
	if e != nil {
		if mode != "cpu" {
			failedAcceleration.Store(mode, true)
			zero := 0
			c.Options.NumGPU = &zero
			e = startLlama(ctx, c)
			if e == nil {
				status := integratedStatus()
				status.Warning = "GPU startup failed; CPU fallback is active"
				llamaStatusValue.Store(status)
			}
			return e
		}
		return e
	}
	llamaProcess = cmd
	llamaTree = tree
	llamaDone = make(chan struct{})
	done := llamaDone
	go func() { _ = cmd.Wait(); close(done) }()
	llamaEndpoint = fmt.Sprintf("http://127.0.0.1:%d", port)
	llamaKey = key
	llamaLoaded = c.Model
	llamaSignature = signature
	deadline := time.Now().Add(2 * time.Minute)
	for time.Now().Before(deadline) {
		req, _ := http.NewRequestWithContext(ctx, "GET", llamaEndpoint+"/health", nil)
		req.Header.Set("Authorization", "Bearer "+key)
		r, e := localClient.Do(req)
		if e == nil {
			r.Body.Close()
			if r.StatusCode == 200 {
				layers := logs.layers()
				device := "CPU"
				if layers > 0 {
					device = mode
				}
				llamaStatusValue.Store(llamaStatus{Device: device, Model: c.Model, OffloadedLayers: layers, Warning: fallbackWarning})
				return nil
			}
		}
		select {
		case <-ctx.Done():
			stopLlamaLocked()
			return ctx.Err()
		case <-done:
			stopLlamaLocked()
			if mode != "cpu" {
				failedAcceleration.Store(mode, true)
				zero := 0
				c.Options.NumGPU = &zero
				e := startLlama(ctx, c)
				if e == nil {
					status := integratedStatus()
					status.Warning = "GPU startup failed; CPU fallback is active"
					llamaStatusValue.Store(status)
				}
				return e
			}
			return runtimeLlamaFailure(cmd, logs, key, model, c, mode, false)
		case <-time.After(200 * time.Millisecond):
		}
	}
	stopLlamaLocked()
	if mode != "cpu" && ctx.Err() == nil {
		failedAcceleration.Store(mode, true)
		zero := 0
		c.Options.NumGPU = &zero
		e := startLlama(ctx, c)
		if e == nil {
			status := integratedStatus()
			status.Warning = "GPU startup failed; CPU fallback is active"
			llamaStatusValue.Store(status)
		}
		return e
	}
	return runtimeLlamaFailure(cmd, logs, key, model, c, mode, true)
}
func llamaChat(ctx context.Context, c Config, m []Message, onEvent func(ChatEvent)) error {
	llamaMu.Lock()
	defer llamaMu.Unlock()
	if e := startLlama(ctx, c); e != nil {
		return e
	}
	if status := integratedStatus(); status.Warning != "" {
		onEvent(ChatEvent{Warning: status.Warning})
	}
	model, e := findLlamaModel(c.Model)
	if e != nil {
		return e
	}
	prepared := []map[string]any{}
	for _, message := range m {
		if len(message.Images) > 0 && model.ProjectorFile == "" {
			return fmt.Errorf("Select a compatible multimodal projector before sending images")
		}
		var content any = message.Content
		if len(message.Images) > 0 {
			parts := []map[string]any{{"type": "text", "text": message.Content}}
			for _, image := range message.Images {
				parts = append(parts, map[string]any{"type": "image_url", "image_url": map[string]string{"url": "data:" + map[bool]string{true: "image/jpeg", false: "image/png"}[strings.HasPrefix(image, "/9j/")] + ";base64," + image}})
			}
			content = parts
		}
		prepared = append(prepared, map[string]any{"role": message.Role, "content": content})
	}

	raw, _ := json.Marshal(map[string]any{"messages": prepared, "stream": true, "stream_options": map[string]bool{"include_usage": true}, "chat_template_kwargs": map[string]bool{"enable_thinking": c.Think}, "top_k": c.Options.TopK, "repeat_penalty": c.Options.RepeatPenalty, "max_tokens": c.Options.NumPredict, "temperature": c.Options.Temperature, "top_p": c.Options.TopP})
	req, e := http.NewRequestWithContext(ctx, "POST", llamaEndpoint+"/v1/chat/completions", bytes.NewReader(raw))
	if e != nil {
		return e
	}
	req.Header.Set("Authorization", "Bearer "+llamaKey)
	req.Header.Set("Content-Type", "application/json")
	r, e := localClient.Do(req)
	if e != nil {
		return e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("llama-server HTTP %d", r.StatusCode)
	}
	var tokenCount int64
	var decodeDuration int64
	scanner := bufio.NewScanner(r.Body)
	scanner.Buffer(make([]byte, 4096), 2<<20)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		line = strings.TrimPrefix(line, "data: ")
		if line == "[DONE]" {
			onEvent(ChatEvent{Done: true, EvalCount: tokenCount, EvalDuration: decodeDuration})
			return nil
		}
		var v struct {
			Choices []struct {
				Delta struct {
					Content   string
					Reasoning string `json:"reasoning_content"`
				}
			}
			Usage struct {
				Completion int64 `json:"completion_tokens"`
			}
			Timings struct {
				Predicted int64   `json:"predicted_n"`
				MS        float64 `json:"predicted_ms"`
			}
		}
		if e = json.Unmarshal([]byte(line), &v); e != nil {
			return e
		}
		if v.Usage.Completion > 0 {
			tokenCount = v.Usage.Completion
		}
		if v.Timings.Predicted > 0 {
			tokenCount = v.Timings.Predicted
		}
		if v.Timings.MS > 0 {
			decodeDuration = int64(v.Timings.MS * 1e6)
		}
		for _, choice := range v.Choices {
			onEvent(ChatEvent{Message: Message{Role: "assistant", Content: choice.Delta.Content, Thinking: choice.Delta.Reasoning}})
		}
	}
	if e = scanner.Err(); e != nil {
		return e
	}
	return io.ErrUnexpectedEOF
}
func llamaAPI(ctx context.Context, method, path string, payload any) (*http.Response, error) {
	var result any
	switch path {
	case "/api/version":
		result = map[string]string{"version": "llama.cpp " + llamaRuntimeVersion()}
	case "/api/tags", "/api/ps":
		rows := []localModel{}
		for _, m := range llamaModels() {
			st, e := os.Stat(filepath.Join(appDir(), "gguf", m.File))
			if e != nil || !st.Mode().IsRegular() || st.Size() != m.Size {
				continue
			}
			if path == "/api/ps" && m.Name != integratedStatus().Model {
				continue
			}
			state := "Ready"
			compatibility := "Compatibility not verified"
			if integratedStatus().Model == m.Name {
				state = "Loaded"
				compatibility = "Compatible with limitations"
			}
			rows = append(rows, localModel{Name: m.Name, Size: m.Size, Architecture: m.Architecture, Quantization: m.Quant, Origin: currentModelDestination(), State: state, Compatibility: compatibility})
		}
		result = map[string]any{"models": rows}
	case "/api/delete":
		raw, _ := json.Marshal(payload)
		var q struct{ Model string }
		json.Unmarshal(raw, &q)
		if e := deleteLlamaModel(ctx, q.Model); e != nil {
			return nil, e
		}
		result = map[string]bool{"ok": true}
	case "/api/show":
		raw, _ := json.Marshal(payload)
		var q struct{ Model string }
		json.Unmarshal(raw, &q)
		found := false
		for _, m := range llamaModels() {
			if m.Name == q.Model {
				found = true
			}
		}
		if !found {
			return nil, fmt.Errorf("Model unavailable")
		}
		m, _ := findLlamaModel(q.Model)
		caps := []string{"completion"}
		if m.ProjectorFile != "" {
			caps = append(caps, "vision")
		}
		if modelSupportsThink(q.Model) || strings.Contains(m.Template, "enable_thinking") {
			caps = append(caps, "thinking")
		}
		result = map[string]any{"capabilities": caps, "model_info": map[string]any{"general.architecture": m.Architecture, m.Architecture + ".context_length": m.Context}}
	default:
		return nil, fmt.Errorf("Operation unavailable for integrated backend; switch to Ollama for this operation")
	}
	raw, _ := json.Marshal(result)
	return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(raw)), Header: http.Header{}}, nil
}
