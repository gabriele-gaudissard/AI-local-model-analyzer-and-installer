package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed llama_capabilities.json
var llamaCapabilityJSON []byte
var llamaCapabilities = func() map[string]map[string]bool {
	var v struct {
		Schema   int
		Runtimes map[string]struct{ Architectures []string }
	}
	if json.Unmarshal(llamaCapabilityJSON, &v) != nil || v.Schema != 1 {
		panic("Invalid embedded runtime capabilities")
	}
	out := map[string]map[string]bool{}
	for version, entry := range v.Runtimes {
		out[version] = map[string]bool{}
		for _, name := range entry.Architectures {
			out[version][name] = true
		}
	}
	return out
}()

type llamaFailure struct {
	Code, Summary, RuntimeVersion, Backend, Model, Architecture, Acceleration string
	Context, Threads                                                          int
	ExitCode                                                                  *int   `json:",omitempty"`
	Log, LogFile                                                              string `json:",omitempty"`
}

func (f *llamaFailure) Error() string { return f.Summary }
func (f *llamaFailure) technical() string {
	raw, _ := json.MarshalIndent(f, "", "  ")
	return string(raw)
}

var diagnosticSecret = regexp.MustCompile(`(?i)(authorization\s*[:=]\s*(?:bearer\s+)?|--api-key[=\s]+|api[_-]?key\s*[:=]\s*)[^\s,;"']+`)

func sanitizeLlamaStartupLog(log, key string) string {
	if key != "" {
		log = strings.ReplaceAll(log, key, "[redacted]")
	}
	log = diagnosticSecret.ReplaceAllString(log, "${1}[redacted]")
	if len(log) > 128<<10 {
		log = log[len(log)-(128<<10):]
	}
	return log
}
func classifyLlamaStartup(log string, timeout bool) (string, string) {
	n := strings.ToLower(log)
	switch {
	case strings.Contains(n, "unknown model architecture"), strings.Contains(n, "unsupported model architecture"):
		return "unsupported_architecture", "The model architecture is not supported by this runtime."
	case strings.Contains(n, "unknown ggml type"), strings.Contains(n, "unsupported quantization"), strings.Contains(n, "unsupported tensor type"):
		return "unsupported_quantization", "The model quantization is not supported by this runtime."
	case strings.Contains(n, "unsupported tokenizer"), strings.Contains(n, "unknown tokenizer"):
		return "unsupported_tokenizer", "The model tokenizer is not supported by this runtime."
	case strings.Contains(n, "failed to parse chat template"), strings.Contains(n, "error parsing template"), strings.Contains(n, "jinja exception"):
		return "chat_template", "The model chat template could not be loaded."
	case strings.Contains(n, "out of device memory"), strings.Contains(n, "out_of_device_memory"), strings.Contains(n, "cudamalloc failed"), strings.Contains(n, "out_of_device_memory"):
		return "insufficient_vram", "The runtime reported insufficient GPU memory."
	case strings.Contains(n, "cannot allocate memory"), strings.Contains(n, "std::bad_alloc"):
		return "insufficient_ram", "The runtime reported insufficient system memory."
	case strings.Contains(n, "vk_error"), strings.Contains(n, "cuda error"), strings.Contains(n, "failed to initialize cuda"):
		return "gpu_error", "The GPU backend failed. Check compatible drivers or use the prepared CPU runtime."
	case strings.Contains(n, "permission denied"), strings.Contains(n, "access is denied"):
		return "file_access", "The runtime could not access a required file."
	case strings.Contains(n, "invalid magic"), strings.Contains(n, "unexpected end of file"), strings.Contains(n, "tensor data is not within the file bounds"):
		return "invalid_model", "The model file is corrupt or incomplete."
	case timeout:
		return "startup_timeout", "The runtime did not become ready before the startup timeout."
	default:
		return "unknown", "The runtime failed to load the model. The cause is unknown; inspect the technical details."
	}
}
func runtimeLlamaFailure(cmd *exec.Cmd, logs *llamaLogCapture, key string, model ggufModel, c Config, mode string, timeout bool) *llamaFailure {
	logs.mu.Lock()
	raw := logs.text
	logs.mu.Unlock()
	raw = sanitizeLlamaStartupLog(raw, key)
	code, summary := classifyLlamaStartup(raw, timeout)
	f := &llamaFailure{Code: code, Summary: summary, RuntimeVersion: llamaRuntimeVersion(), Backend: "llama.cpp", Model: model.Name, Architecture: model.Architecture, Acceleration: mode, Context: c.Options.NumCtx, Threads: c.Options.NumThread, Log: raw}
	if cmd != nil && cmd.ProcessState != nil {
		exit := cmd.ProcessState.ExitCode()
		f.ExitCode = &exit
	}
	// Only startup output is persisted. Generation requests, chat, memory,
	// authorization keys and complete command lines are never written here.
	f.LogFile = filepath.Join(appDir(), "logs", "llama-startup-failure.json")
	if e := atomicWrite(f.LogFile, []byte(f.technical())); e != nil {
		f.LogFile = ""
	}
	return f
}
func validateLlamaArchitecture(m ggufMetadata) error {
	if capabilities, known := llamaCapabilities[llamaRuntimeVersion()]; !known {
		return fmt.Errorf("Runtime capabilities are unavailable; compatibility has not been verified.")
	} else if !capabilities[m.Architecture] {
		return &llamaFailure{Code: "unsupported_architecture", Summary: "The model architecture is not supported by this runtime.", Architecture: m.Architecture, RuntimeVersion: llamaRuntimeVersion(), Backend: "llama.cpp"}
	}
	return nil
}
