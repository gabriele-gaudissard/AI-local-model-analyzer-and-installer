//go:build darwin || linux

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func runCommand(name string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	b, _ := exec.CommandContext(ctx, name, args...).Output()
	return strings.TrimSpace(string(b))
}
func num(s string) float64 { v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64); return v }
func portableHardware() Hardware {
	h := Hardware{CPU: runtime.GOARCH, GPU: "Unknown / shared", Cores: runtime.NumCPU(), Integrated: true}
	dir, _ := os.UserHomeDir()
	if x := os.Getenv("OLLAMA_MODELS"); x != "" {
		dir = x
	}
	if isPortable() {
		dir = portableRoot
	}
	for dir != "" {
		var s syscall.Statfs_t
		if syscall.Statfs(dir, &s) == nil {
			h.Disk = float64(s.Bavail) * float64(s.Bsize) / (1 << 30)
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	if runtime.GOOS == "darwin" {
		h.CPU = runCommand("sysctl", "-n", "machdep.cpu.brand_string")
		if h.CPU == "" {
			h.CPU = runtime.GOARCH
		}
		h.RAM = num(runCommand("sysctl", "-n", "hw.memsize")) / (1 << 30)
		if runtime.GOARCH == "arm64" {
			h.GPU = "Apple Silicon (unified memory)"
		}
	} else {
		if b, e := os.ReadFile("/proc/meminfo"); e == nil {
			for _, l := range strings.Split(string(b), "\n") {
				f := strings.Fields(l)
				if len(f) < 2 {
					continue
				}
				switch f[0] {
				case "MemTotal:":
					h.RAM = num(f[1]) / (1 << 20)
				case "MemAvailable:":
					h.Available = num(f[1]) / (1 << 20)
				}
			}
		}
		if b, e := os.ReadFile("/proc/cpuinfo"); e == nil {
			for _, l := range strings.Split(string(b), "\n") {
				k, v, ok := strings.Cut(l, ":")
				if ok && strings.TrimSpace(k) == "model name" {
					h.CPU = strings.TrimSpace(v)
					break
				}
			}
		}
		for _, l := range strings.Split(runCommand("nvidia-smi", "--query-gpu=name,memory.total", "--format=csv,noheader,nounits"), "\n") {
			n, v, ok := strings.Cut(l, ",")
			if ok && num(v)/1024 > h.VRAM {
				h.GPU = strings.TrimSpace(n)
				h.VRAM = num(v) / 1024
				h.Integrated = false
			}
		}
	}
	return completeHardware(h)
}
func portableOllama(ctx context.Context) error {
	if backendName() == "llama.cpp" {
		return nil
	}
	if isPortable() {
		return startPortableRuntime(ctx)
	}
	return prepareStandardRuntime(ctx, func(map[string]any) {})
}

func launchBrowser(url string) error {
	name := "xdg-open"
	if runtime.GOOS == "darwin" {
		name = "open"
	}
	c := exec.Command(name, url)
	if e := c.Start(); e != nil {
		return e
	}
	go func() { _ = c.Wait() }()
	return nil
}
func main() {
	if handleLayoutMigration() {
		return
	}
	if handlePortableShell() {
		return
	}
	if handleRuntimeGuardian() {
		return
	}
	if handlePortableModelInstall() {
		return
	}
	edition = "universal"
	detectBootstrap()
	if e := initPortable(); e != nil {
		if portableConsentCancelled(e) {
			return
		}
		fmt.Fprintln(os.Stderr, e)
		return
	}
	if handlePortableUpdate() {
		return
	}
	if contains(os.Args, "--portable-runtime") {
		runPortableBroker()
		return
	}
	if handleUpdateHelper() {
		return
	}
	if handleStandardAutomaticUpdate() { return }
	if handleAutomaticPortableRestart() { return }
	if e := initializeBackendUnlessTrial(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		return
	}
	loadLanguage()
	webMain(chatLaunchMode())
}
