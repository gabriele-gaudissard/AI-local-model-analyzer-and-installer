package main

// Standard means an instruction-tuned model without intentional refusal-removal
// modifications. It does not imply a guarantee about model behavior.
var standardModels = []Model{
	{"Qwen/Qwen2.5-0.5B-Instruct-GGUF", "Qwen2.5 0.5B", .5, .5, 2, 2, 2, false},
	{"Qwen/Qwen2.5-1.5B-Instruct-GGUF", "Qwen2.5 1.5B", 1.5, 1.5, 3, 3, 3, false},
	{"Qwen/Qwen2.5-3B-Instruct-GGUF", "Qwen2.5 3B", 3, 3, 4.5, 4, 4, false},
	{"Qwen/Qwen2.5-7B-Instruct-GGUF", "Qwen2.5 7B", 7, 7, 6, 6, 5.5, false},
	{"Qwen/Qwen2.5-14B-Instruct-GGUF", "Qwen2.5 14B", 14, 14, 7, 7, 6.5, false},
	{"Qwen/Qwen2.5-32B-Instruct-GGUF", "Qwen2.5 32B", 32, 32, 8, 8, 7.5, false},
	{"Qwen/Qwen2.5-Coder-1.5B-Instruct-GGUF", "Qwen2.5 Coder 1.5B", 1.5, 1.5, 3, 4, 3, false},
	{"Qwen/Qwen2.5-Coder-3B-Instruct-GGUF", "Qwen2.5 Coder 3B", 3, 3, 4, 5.5, 4, false},
	{"Qwen/Qwen2.5-Coder-7B-Instruct-GGUF", "Qwen2.5 Coder 7B", 7, 7, 5.8, 7.2, 5.5, false},
	{"Qwen/Qwen2.5-Coder-14B-Instruct-GGUF", "Qwen2.5 Coder 14B", 14, 14, 6.5, 8.3, 6, false},
	{"Qwen/Qwen2.5-Coder-32B-Instruct-GGUF", "Qwen2.5 Coder 32B", 32, 32, 7.5, 9, 7, false},
	{"Qwen/Qwen3-0.6B-GGUF", "Qwen3 0.6B", .6, .6, 2.5, 2.5, 3, true},
	{"Qwen/Qwen3-1.7B-GGUF", "Qwen3 1.7B", 1.7, 1.7, 3.5, 3.5, 4, true},
	{"Qwen/Qwen3-4B-GGUF", "Qwen3 4B", 4, 4, 5.5, 5.5, 6, true},
	{"Qwen/Qwen3-8B-GGUF", "Qwen3 8B", 8, 8, 7, 7, 7.5, true},
	{"Qwen/Qwen3-14B-GGUF", "Qwen3 14B", 14, 14, 7.8, 7.8, 8, true},
	{"Qwen/Qwen3-32B-GGUF", "Qwen3 32B", 32, 32, 8.8, 8.8, 9, true},
	{"ggml-org/gemma-3-1b-it-GGUF", "Gemma 3 1B", 1, 1, 3, 2.5, 3, false},
	{"ggml-org/gemma-3-4b-it-GGUF", "Gemma 3 4B", 4, 4, 5, 4.5, 5, false},
	{"ggml-org/gemma-3-12b-it-GGUF", "Gemma 3 12B", 12, 12, 7.5, 6.5, 7, false},
	{"ggml-org/gemma-3-27b-it-GGUF", "Gemma 3 27B", 27, 27, 8.5, 7.8, 8, false},
	{"ggml-org/DeepSeek-R1-Distill-Qwen-7B-GGUF", "DeepSeek R1 Distill 7B", 7, 7, 6.5, 7, 8, false},
	{"ggml-org/DeepSeek-R1-Distill-Qwen-14B-GGUF", "DeepSeek R1 Distill 14B", 14, 14, 7.5, 8, 8.5, false},
	{"unsloth/Qwen3.5-0.8B-GGUF", "Qwen3.5 0.8B", 0.8, 0.8, 2.7, 2.5, 2.8, true},
	{"unsloth/Qwen3.5-2B-GGUF", "Qwen3.5 2B", 2, 2, 4, 4, 4, true},
	{"unsloth/Qwen3.5-4B-GGUF", "Qwen3.5 4B", 4, 4, 5.8, 5.8, 6, true},
	{"unsloth/Qwen3.5-9B-GGUF", "Qwen3.5 9B", 9, 9, 7.8, 7.8, 7.9, true},
	{"unsloth/Qwen3.5-27B-GGUF", "Qwen3.5 27B", 27, 27, 9, 9, 9, true},
	{"unsloth/Qwen3.5-35B-A3B-GGUF", "Qwen3.5 35B-A3B", 35, 3, 8.9, 8.9, 9, true},
	{"unsloth/Qwen3.8-27B-GGUF", "Qwen3.8 27B", 27, 27, 9.3, 9.3, 9.3, true},
	{"unsloth/Qwen3.8-Flash-Next-GGUF", "Qwen3.8 Flash Next", 177, 16, 9.5, 9.5, 9.5, true},
	{"ggml-org/Qwen3-Coder-30B-A3B-Instruct-GGUF", "Qwen3 Coder 30B-A3B", 31, 3, 8, 9.2, 8, false},
	{"bartowski/microsoft_Phi-4-mini-instruct-GGUF", "Phi-4 Mini", 3.8, 3.8, 5.5, 5.7, 5.6, false},
	{"bartowski/phi-4-GGUF", "Phi-4 14B", 14, 14, 7.6, 7.7, 8, false},
	{"bartowski/mistralai_Mistral-Small-3.2-24B-Instruct-2506-GGUF", "Mistral Small 3.2 24B", 24, 24, 8.4, 8.2, 8, false},
	{"unsloth/gpt-oss-20b-GGUF", "GPT-OSS 20B", 21, 3.6, 8.2, 8.5, 8.8, true},
	{"unsloth/gpt-oss-120b-GGUF", "GPT-OSS 120B", 117, 5.1, 9.6, 9.5, 9.7, true},
	{"bartowski/Llama-3.2-1B-Instruct-GGUF", "Llama 3.2 1B", 1, 1, 2.7, 2.4, 2.5, false},
	{"bartowski/Llama-3.2-3B-Instruct-GGUF", "Llama 3.2 3B", 3, 3, 4.7, 4.2, 4.4, false},
	{"bartowski/Meta-Llama-3.1-8B-Instruct-GGUF", "Llama 3.1 8B", 8, 8, 6.6, 6.3, 6.2, false},
	{"bartowski/Llama-3.3-70B-Instruct-GGUF", "Llama 3.3 70B", 70, 70, 9, 8.5, 8.5, false},
	{"bartowski/Mistral-Nemo-Instruct-2407-GGUF", "Mistral Nemo 12B", 12, 12, 6.8, 6.5, 6.5, false},
	{"Qwen/Qwen2.5-Coder-0.5B-Instruct-GGUF", "Qwen2.5 Coder 0.5B", 0.5, 0.5, 2, 2.5, 2, false},
	{"Qwen/Qwen3-30B-A3B-GGUF", "Qwen3 30B-A3B", 30, 3, 8.1, 8.1, 8.2, true},
}

func modelCatalog(kind string) []Model {
	if kind == "Uncensored" { return models }
	return standardModels
}

func allModels() []Model {
	return append(append([]Model{}, standardModels...), models...)
}
