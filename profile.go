package main

import "fmt"

// Conservative per-use defaults. The selected candidate's fitted context is
// the upper bound; Ollama still decides the actual accelerator offload.
func personalizedConfig(c Candidate, use, priority string, h Hardware) Config {
	v := configFor(c, priority)
	v.Use, v.Priority = use, priority
	switch use {
	case "Coding":
		v.Options.Temperature, v.Options.TopP, v.Options.TopK, v.Options.RepeatPenalty = .2, .9, 30, 1.05
		v.Options.NumPredict = 4096
	case "Research / reasoning":
		v.Options.Temperature, v.Options.TopP, v.Options.TopK, v.Options.RepeatPenalty = .45, .95, 40, 1.05
		v.Options.NumPredict = 4096
		v.Think = c.Model.Think && priority != "Speed"
	case "Creative writing":
		v.Options.Temperature, v.Options.TopP, v.Options.TopK, v.Options.RepeatPenalty = .85, .95, 60, 1.1
		v.Options.NumPredict = 3072
	default:
		v.Options.Temperature, v.Options.TopP, v.Options.TopK, v.Options.RepeatPenalty = .6, .9, 40, 1.05
		v.Options.NumPredict = 2048
	}
	if priority == "Speed" { v.Options.NumPredict = min(v.Options.NumPredict, 1024); v.Think = false }
	if priority == "Capability" && use != "Daily use" { v.Options.NumPredict = 6144 }
	v.Options.NumPredict = min(v.Options.NumPredict, max(512, c.Context/2))
	if h.Cores > 0 { v.Options.NumThread = max(1,min(32,(h.Cores+1)/2)) }
	return v
}
func profileText(v Config) string {
	return fmt.Sprintf("%s / %s | Context: %d | Max output: %d | Temperature: %.2f | Top-p: %.2f | Top-k: %d | Repeat penalty: %.2f | CPU threads: %d | Reasoning: %t",v.Use,v.Priority,v.Options.NumCtx,v.Options.NumPredict,v.Options.Temperature,v.Options.TopP,v.Options.TopK,v.Options.RepeatPenalty,v.Options.NumThread,v.Think)
}
const chatHelp = "/help — Show commands\n/new — Clear conversation\n/settings — Show saved model parameters\n/save — Export chat locally as text\n/stop — Cancel generation (Stop button also works)\n"
