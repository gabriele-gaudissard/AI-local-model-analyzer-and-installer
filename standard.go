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
}

func modelCatalog(kind string) []Model {
	if kind == "Uncensored" { return models }
	return standardModels
}

func allModels() []Model {
	return append(append([]Model{}, standardModels...), models...)
}
