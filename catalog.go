package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Scores are expert heuristics, not measured benchmark results.
type Model struct {
	Repo, Name                           string
	Total, Active, Quality, Code, Reason float64
	Think                                bool
}

var models = []Model{
	{"mradermacher/Qwen3.5-0.8B-heretic-GGUF", "Qwen3.5 0.8B Heretic", .8, .8, 2, 2, 2, true},
	{"mradermacher/Qwen3.5-2B-heretic-v3b-GGUF", "Qwen3.5 2B Heretic", 2, 2, 3, 3, 3, true},
	{"mradermacher/heretic-qwen3.5-4b-GGUF", "Qwen3.5 4B Heretic", 4, 4, 5, 5, 5, true},
	{"mradermacher/Qwen3.5-9B-ultra-uncensored-heretic-v2-GGUF", "Qwen3.5 9B Ultra Heretic", 9, 9, 7.8, 7.6, 7.6, true},
	{"mradermacher/Qwen3.5-9B-heretic-GGUF", "Qwen3.5 9B Heretic", 9, 9, 7.7, 7.5, 7.5, true},
	{"mradermacher/Huihui-Qwen3.5-9B-abliterated-GGUF", "Qwen3.5 9B Abliterated", 9, 9, 7.6, 7.5, 7.5, true},
	{"mradermacher/DeepSeek-V4-Pro-Qwen3.5-4B-UNCENSORED-heretic-GGUF", "DeepSeek distill Qwen3.5 4B", 4, 4, 5.1, 5.1, 5.5, true},
	{"mradermacher/DeepSeek-V4-Pro-Qwen3.5-9B-UNCENSORED-heretic-GGUF", "DeepSeek distill Qwen3.5 9B", 9, 9, 7.7, 7.8, 7.9, true},
	{"mradermacher/Qwen3.8-9B-Distill-uncensored-heretic-GGUF", "Qwen3.8 9B Distill", 9, 9, 7.8, 7.8, 7.9, true},
	{"mradermacher/Ornith-1.5-9B-uncensored-GGUF", "Ornith 1.5 9B", 9, 9, 7.5, 7, 7, false},
	{"mradermacher/Qwen3.5-27B-heretic-GGUF", "Qwen3.5 27B Heretic", 27, 27, 9, 9, 9, true},
	{"mradermacher/Qwen3.6-27B-heretic-GGUF", "Qwen3.6 27B Heretic", 27, 27, 9.3, 9.3, 9.3, true},
	{"mradermacher/Qwen3.6-27B-Ultimate-Uncensored-heretic-GGUF", "Qwen3.6 27B Ultimate", 27, 27, 9.2, 9.2, 9.2, true},
	{"mradermacher/Qwen3.6-35B-A3B-uncensored-heretic-GGUF", "Qwen3.6 35B-A3B Heretic", 35, 3, 9.1, 9.1, 9.1, true},
	{"mradermacher/Qwen3.6-35B-A3B-heretic-v2-GGUF", "Qwen3.6 35B-A3B Heretic v2", 35, 3, 9, 9, 9, true},
	{"mradermacher/Qwen4-35B-A3B-Uncensored-Heretic-v2-GGUF", "Qwen4 MoE Heretic v2 (56B reported)", 56, 3, 9.4, 9.4, 9.4, true},
	{"mradermacher/Huihui-Qwen3-Coder-30B-A3B-Instruct-abliterated-GGUF", "Qwen3 Coder 30B-A3B", 31, 3, 7.8, 9.2, 7.8, false},
	{"tensorblock/Qwen2.5-Coder-14B-Instruct-abliterated-GGUF", "Qwen2.5 Coder 14B", 14, 14, 6, 8.2, 6, false},
	{"tensorblock/Qwen2.5-Coder-32B-Instruct-abliterated-GGUF", "Qwen2.5 Coder 32B", 32, 32, 7.5, 8.9, 7, false},
	{"RichardErkhov/huihui-ai_-_Qwen2.5-Coder-7B-Instruct-abliterated-gguf", "Qwen2.5 Coder 7B", 7, 7, 5.8, 7, 5.5, false},
	{"tensorblock/Qwen2.5-7B-Instruct-abliterated-GGUF", "Qwen2.5 7B", 7, 7, 6, 6, 5.5, false},
	{"tensorblock/Qwen2.5-32B-Instruct-abliterated-GGUF", "Qwen2.5 32B", 32, 32, 8, 7.8, 7.5, false},
	{"mradermacher/gemma-3-4b-it-heretic-GGUF", "Gemma 3 4B Heretic", 4, 4, 4.7, 4, 4.5, false},
	{"mradermacher/gemma-3-12b-it-ultra-uncensored-heretic-GGUF", "Gemma 3 12B Heretic", 12, 12, 7.1, 6.1, 6.7, false},
	{"mradermacher/gemma-3-27b-it-heretic-GGUF", "Gemma 3 27B Heretic", 27, 27, 8.4, 7.5, 7.7, false},
	{"mradermacher/gpt-oss-20b-uncensored-heretic-GGUF", "GPT-OSS 20B Heretic", 21, 3.6, 8.2, 8.5, 8.8, true},
	{"mradermacher/gpt-oss-120b-heretic-GGUF", "GPT-OSS 120B Heretic", 117, 5.1, 9.6, 9.5, 9.7, true},
	{"mradermacher/Mistral-Nemo-2407-12B-Thinking-Claude-Gemini-GPT5.2-Uncensored-HERETIC-GGUF", "Mistral Nemo 12B Heretic", 12, 12, 6.8, 6.5, 6.8, false},
	{"mradermacher/Llama-3.1-8B-Instruct-abliterated-GGUF", "Llama 3.1 8B Abliterated", 8, 8, 6.4, 6, 6, false},
	{"mradermacher/Llama-3.3-70B-Instruct-abliterated-GGUF", "Llama 3.3 70B Abliterated", 70, 70, 8.9, 8.3, 8.4, false},
	{"tensorblock/Mistral-Small-24B-Instruct-2501-abliterated-GGUF", "Mistral Small 24B Abliterated", 24, 24, 7.9, 7.6, 7.4, false},
	{"tensorblock/DeepSeek-R1-Distill-Qwen-14B-abliterated-v2-GGUF", "DeepSeek R1 Distill 14B", 14, 14, 7.1, 7.5, 8, false},
	{"mradermacher/Qwen3-14B-abliterated-GGUF", "Qwen3 14B Abliterated", 14, 14, 7.3, 7.4, 7.5, true},
	{"huihui-ai/Huihui-Qwen3.8-27B-abliterated-GGUF", "Qwen3.8 27B Abliterated", 27, 27, 9.1, 9.1, 9.1, true},
	{"0bserverx/Qwen3.8-27B-Heretic-Abliterated-Uncensored-GGUF", "Qwen3.8 27B Heretic", 27, 27, 9, 9, 9, true},
	{"huihui-ai/Huihui-Qwen3.6-35B-A3B-abliterated-MTP-GGUF", "Qwen3.6 35B-A3B Abliterated", 35, 3, 9, 9, 9, true},
	{"bartowski/Goekdeniz-Guelmez_Josiefied-Qwen3-8B-abliterated-v1-GGUF", "Qwen3 8B Josiefied", 8, 8, 7, 7, 7, true},
	{"bartowski/huihui-ai_Qwen3-14B-abliterated-GGUF", "Qwen3 14B Huihui", 14, 14, 7.5, 7.5, 7.8, true},
	{"richardyoung/Qwen3-14B-abliterated-GGUF", "Qwen3 14B Abliterated (RY)", 14, 14, 7.4, 7.4, 7.7, true},
	{"huihui-ai/Huihui-Inkling-2-Mini-abliterated-GGUF", "Inkling 2 Mini Abliterated", 26, 26, 8.6, 8, 8, false},
	{"culturerevolt/gemma-4-12b-heretic-abliterated-GGUF", "Gemma 4 12B Heretic", 12, 12, 8, 7, 7.5, false},
	{"huihui-ai/Huihui-gemma-4-12B-it-qat-q4_0-unquantized-abliterated-GGUF", "Gemma 4 12B Huihui", 12, 12, 8, 7, 7.5, false},
	{"huihui-ai/Huihui-gemma-4-31B-it-qat-q4_0-unquantized-abliterated-GGUF", "Gemma 4 31B Huihui", 31, 31, 9, 8.5, 8.5, false},
	{"orcarouter/LFM3-1.7B-abliterated-GGUF", "LFM3 1.7B Abliterated", 1.7, 1.7, 3.6, 3, 3.2, false},
	{"DavidAU/OpenAi-GPT-oss-20b-abliterated-uncensored-NEO-Imatrix-gguf", "GPT-OSS 20B NEO", 21, 3.6, 8.1, 8.3, 8.5, true},
	{"OpenUncensored/Qwen4-35B-A3B-Uncensored-GGUF", "Qwen4 35B-A3B Uncensored", 56, 3, 9.4, 9.4, 9.4, true},
	{"orcarouter/Qwen4-35B-A3B-abliterated-GGUF", "Qwen4 35B-A3B Abliterated", 56, 3, 9.4, 9.4, 9.4, true},
	{"synthetic0x/Qwen4-35B-A3B-Heretic-GGUF", "Qwen4 35B-A3B Heretic", 56, 3, 9.4, 9.4, 9.4, true},
	{"bartowski/OpenUncensored_Qwen4-35B-A3B-Uncensored-GGUF", "Qwen4 35B-A3B Uncensored (bartowski)", 56, 3, 9.4, 9.4, 9.4, true},
	{"dealignai/Qwen4-35B-A3B-UNCENSORED-GGUF", "Qwen4 35B-A3B Dealign", 56, 3, 9.4, 9.4, 9.4, true},
	{"huihui-ai/Huihui-Qwen4-35B-A3B-abliterated-GGUF", "Qwen4 35B-A3B Huihui", 56, 3, 9.4, 9.4, 9.4, true},
	{"AtomicChat/Inkling-2-Mini-Uncensored-GGUF", "Inkling 2 Mini Uncensored", 26, 26, 8.4, 8, 8.2, false},
	{"HauhauCS/Qwen3.5-35B-A3B-Uncensored-HauhauCS-Aggressive", "Qwen3.5 35B-A3B HauhauCS", 35, 3, 8.9, 8.9, 8.9, true},
	{"HauhauCS/Gemma-4-E4B-Uncensored-HauhauCS-Aggressive", "Gemma 4 E4B HauhauCS", 8, 8, 6.4, 6, 6.2, false},
	{"Jiunsong/supergemma4-26b-uncensored-gguf-v2", "SuperGemma 4 26B", 26, 4, 8.7, 8.2, 8.5, false},
	{"philbert440/Qwen3.8-27B-Uncensored-Cyber-GGUF", "Qwen3.8 27B Uncensored", 27, 27, 9, 9, 9, true},
	{"llmfan46/Qwen3-Coder-Next-Uncensored-Heretic-GGUF", "Qwen3 Coder Next Heretic", 80, 3, 9, 9.5, 9, false},
	{"mradermacher/Qwen2.5-1.5B-Instruct-heretic-ara-GGUF", "Qwen2.5 1.5B Heretic", 1.5, 1.5, 3, 3, 3, false},
	{"mradermacher/LFM3-1.7B-abliterated-GGUF", "LFM3 1.7B Heretic", 1.7, 1.7, 3.6, 3.2, 3.5, false},
	{"mradermacher/Qwen3.8-4B-Distill-ARA-Abliterated-GGUF", "Qwen3.8 4B Distill", 4, 4, 5.8, 5.8, 6, true},
	{"mradermacher/Arete-27B-Heretic-ARA-GGUF", "Arete 27B Heretic", 27, 27, 8.8, 8.6, 8.7, false},
	{"MANURL/Huihui-Qwen3-8B-abliterated-v2-GGUF", "Qwen3 8B Huihui v2", 8, 8, 7, 7, 7, true},
	{"lemuralabs/Llama-3.2-3B-Uncensored-GGUF", "Llama 3.2 3B Uncensored", 3, 3, 4.6, 4.2, 4.3, false},
	{"BlossomsAI/Qwen2.5-Coder-7B-Instruct-Uncensored-GGUF", "Qwen2.5 Coder 7B Uncensored", 7, 7, 5.8, 7, 5.5, false},
	{"mradermacher/Gemma-The-Writer-9B-HERETIC-Uncensored-Abliterated-GGUF", "Gemma Writer 9B Heretic", 9, 9, 6.8, 5.5, 6, false},
	{"mradermacher/gemma-4-31B-it-uncensored-heretic-v2-i1-GGUF", "Gemma 4 31B Heretic", 31, 31, 9, 8.5, 8.5, false},
	{"mradermacher/Gemma-4-E4B-Abliterated-Uncensored-i1-GGUF", "Gemma 4 E4B Abliterated", 8, 8, 6.4, 6, 6.2, false},
	{"Youssofal/Qwen3.6-27B-Abliterated-Heretic-Uncensored-GGUF", "Qwen3.6 27B Abliterated", 27, 27, 9, 9, 9, true},
	{"xCloudinfo/Qwen3.8-27B-Uncensored-GGUF", "Qwen3.8 27B xCloud", 27, 27, 9, 9, 9, true},
	{"Kujirachan/Underdog-Saluki-27B-1.0-MTP-Abliterated-GGUF", "Underdog Saluki 27B", 27, 27, 8.8, 8.6, 8.7, false},
	{"mradermacher/Qwen4-35B-A3B-Uncensored-v2-GGUF", "Qwen4 35B-A3B Heretic v2", 56, 3, 9.4, 9.4, 9.4, true},
	{"mradermacher/Qwen3.5-0.8B-Uncensored-Peymandc-V2-i1-GGUF", "Qwen3.5 0.8B Uncensored v2", 0.8, 0.8, 2.5, 2.5, 2.5, true},
	{"mradermacher/Qwen3.5-9B-DS-v4-Flash-uncensored-heretic-i1-GGUF", "Qwen3.5 9B Distill Heretic", 9, 9, 7.8, 7.8, 7.9, true},
	{"mradermacher/SmolLM3-3B-gabliterated-GGUF", "SmolLM3 3B Gabliterated", 3, 3, 4.9, 4.6, 4.9, false},
	{"mradermacher/Huihui-SmolLM3-3B-abliterated-GGUF", "SmolLM3 3B Huihui", 3, 3, 4.9, 4.6, 4.9, false},
}

type Hardware struct {
 OS,Architecture,GPUDriver string
 VRAMAvailable *float64 `json:",omitempty"`
	CPU, GPU        string
	RAM, VRAM, Disk float64
	Cores           int
	Integrated      bool
	Available       float64
}
type Quant struct {
	Name            string
	Factor, Quality float64
}

var quants = []Quant{{"Q2_K", .38, -1.6}, {"Q3_K_S", .47, -1.05}, {"Q3_K_L", .55, -.65}, {"IQ3_XXS", .43, -1.15}, {"IQ3_M", .50, -.9}, {"IQ4_NL", .59, -.2}, {"UD-IQ4_XS", .58, -.1}, {"UD-Q3_K_XL", .54, -.6}, {"UD-Q5_K_XL", .78, .35}, {"UD-Q6_K_XL", .89, .55}, {"UD-Q8_K_XL", 1.12, .7}, {"IQ4_XS", .58, -.15}, {"Q4_0", .62, -.2}, {"Q4_K_S", .63, -.1}, {"Q5_K_S", .74, .25}, {"UD-Q4_K_XL", .67, .1}, {"Q3_K_M", .51, -.85}, {"Q4_K_M", .65, 0}, {"Q5_K_M", .76, .35}, {"Q6_K", .87, .55}, {"Q8_0", 1.09, .7}}

type Candidate struct {
	Model                  Model
	Quant                  Quant
	Size, RAM, VRAM, Score float64
	Context                int
	FullGPU                bool
	Verified               bool
}

func (c Candidate) Tag() string { return "hf.co/" + c.Model.Repo + ":" + c.Quant.Name }
func fit(h Hardware, m Model, q Quant, size float64, use, priority string) (Candidate, bool) {
	// All sizes here are decimal GB. Input RAM/VRAM GiB converted to decimal GB.
	ram := h.RAM * 1.073741824
	vram := h.VRAM * 1.073741824
	if h.Integrated {
		vram = 0
	}
	// Unknown graphics drivers or older cards may not support offload. Use conservative planning.
	gpuName := strings.ToLower(h.GPU)
	if strings.Contains(gpuName, "basic display") || strings.Contains(gpuName, "gt 710") || strings.Contains(gpuName, "gt 730") {
		vram = 0
	}
	if h.Available > 0 {
		ram = math.Min(ram, h.Available*1.073741824+3)
	}
	reserve := math.Max(4, ram*.20)
	budget := ram - reserve
	gpuBudget := math.Max(0, vram-math.Max(1.5, vram*.14))
	if size <= 0 {
		size = m.Total*q.Factor + .45
		if m.Total == 9 && strings.Contains(m.Repo, "Qwen3.5-9B-ultra") {
			if q.Name == "Q5_K_M" {
				size = 6.47
			}
			if q.Name == "Q4_K_M" {
				size = 5.63
			}
		}
	}
	ctx := 4096
	if use == "Coding" || use == "Research / reasoning" { ctx = 8192 }
	if use == "Creative writing" { ctx = 8192 }
	if priority == "Capability" && h.RAM+h.VRAM >= 32 { ctx = 16384 }
	if priority == "Speed" { ctx = 2048; if use == "Coding" || use == "Research / reasoning" { ctx = 4096 } }
	// Reserve for runtime, KV cache, duplicated host weights during load. No double-counting shared iGPU memory.
	for ctx >= 2048 {
		overhead := 1.5 + math.Max(.4, m.Total*.045)*float64(ctx)/4096
		need := size + overhead
		gpu := math.Min(gpuBudget, need)
		host := math.Max(1.5, need-gpu) + math.Min(size*.18, 3)
		if host <= budget && (h.Disk <= 0 || size+4 <= h.Disk*1.073741824) {
			quality := m.Quality
			if use == "Coding" {
				quality = m.Code
			}
			if use == "Research / reasoning" {
				quality = m.Reason
			}
			quality += q.Quality
			full := gpuBudget >= need
			frac := math.Min(1, gpuBudget/need)
			if h.Integrated {
				frac = 0
			}
			// CPU speed is estimated from active parameters, cores and approximate GPU offload.
			cpuFactor := math.Sqrt(float64(max(h.Cores, 2)) / 8)
			cpuName := strings.ToLower(h.CPU)
			if strings.Contains(cpuName, "celeron") || strings.Contains(cpuName, "pentium") || strings.Contains(cpuName, "atom") {
				cpuFactor *= .65
			}
			if strings.Contains(cpuName, "core ultra") || strings.Contains(cpuName, "ryzen 9") || strings.Contains(cpuName, "threadripper") {
				cpuFactor *= 1.15
			}
			speed := math.Log(1+24/(m.Active*q.Factor+.8)*cpuFactor) * (1 + .9*frac)
			if full {
				speed += 1.3
			}
			if m.Total > m.Active*3 && !full {
				speed -= .2 + (1-frac)*math.Log1p(size/6)*.6
			}
			score := quality*1.5 + speed*2.0
			if priority == "Speed" {
				score = quality*1.35 + speed*3.1 - (1-frac)*size*.09
				if quality < 4.5 {
					score -= (4.5 - quality) * 1.5
				}
			}
			if priority == "Capability" {
				score = quality*3.1 + speed*.5
			}
			if use == "Creative writing" {
				score += .1 * m.Quality
			}
			if q.Name == "Q3_K_M" {
				score -= .4
			}
			if ctx < 4096 && priority != "Speed" {
				score -= .4
			}
			return Candidate{m, q, size, host, gpu, score, ctx, full, false}, true
		}
		ctx /= 2
	}
	return Candidate{}, false
}
func rank(h Hardware, use, priority string) []Candidate {
	return rankType(h, use, priority, "Uncensored")
}
func rankType(h Hardware, use, priority, kind string) []Candidate {
	var out []Candidate
	for _, m := range modelCatalog(kind) {
		for _, q := range quants {
			if c, ok := fit(h, m, q, 0, use, priority); ok {
				out = append(out, c)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out
}
func configFor(c Candidate, priority string) Config {
	v := defaults()
	v.Model = c.Tag()
	v.Options.NumCtx = c.Context
	v.Think = c.Model.Think && priority == "Capability"
	if priority == "Speed" { v.Options.NumPredict = 1024 }
	return v
}
func resultText(c Candidate) string {
	return fmt.Sprintf("%s | %s\r\nWeights: %.1f GB | estimated host RAM: %.1f GB | GPU memory: %.1f GB\r\nContext: %d tokens | %s\r\n%s", c.Model.Name, c.Quant.Name, c.Size, c.RAM, c.VRAM, c.Context, map[bool]string{true: "likely full GPU offload", false: "CPU / partial GPU offload"}[c.FullGPU], c.Tag())
}
