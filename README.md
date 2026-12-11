# AI Local Model Analyzer and Installer

**Find the right local AI model for your hardware — and install it without using a terminal.**

A Windows x64 model advisor and graphical installer for Ollama and community-modified GGUF models hosted on Hugging Face.

## Download

[Download the Windows x64 installer (.exe)](downloads/LocalAI_Universal_Setup.exe) · [SHA-256 checksum](downloads/SHA256SUMS.txt)

[Download the complete v3.0 Windows installer and source package (ZIP)](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/raw/main/downloads/AI-local-model-analyzer-and-installer.zip)

Extract the archive and open `downloads/LocalAI_Universal_Setup.exe`. It contains the complete Go sources, installer and SHA-256 checksum.

## Features

- Automatic hardware detection or manual CPU, GPU, RAM, dedicated VRAM, CPU core and disk configuration.
- Model ranking based on intended use: everyday chat, coding, reasoning or creative writing.
- Speed, balanced and capability preferences.
- Analyze-only and analyze-and-install modes.
- Curated catalog of 33 repository entries and five candidate quantizations, subject to availability.
- Live Hugging Face metadata checks for file sizes and available GGUF variants.
- Automatic Ollama setup when required; reuse existing installations and models.
- Downloaded GB / total GB, percentage, transfer speed, estimated remaining time and elapsed time.
- Desktop shortcut and local chat with streaming, stop, new conversation, optional reasoning and CPU-only generation.

## Screenshots

<!-- actual-screenshots:start -->
Screenshots captured from the published Windows executable running on a Windows GitHub-hosted virtual machine. Hardware and download values reflect that test environment; no UI mockups or reconstructed images are used.

![Hardware advisor — actual Windows window](docs/screenshots/hardware-advisor.png)

![Model analysis — actual Windows window](docs/screenshots/model-results.png)

![Download progress — actual Windows window](docs/screenshots/download-progress.png)
<!-- actual-screenshots:end -->

## Requirements

Windows 10/11 x64. RAM, VRAM and free disk space depend on the selected model. Internet access is needed for metadata and initial installation; local chat works offline afterward.

## How to use

1. Open the Windows installer.
2. Select **Auto-detect hardware** or enter the hardware details manually.
3. Choose your primary use and performance priority.
4. Select **Analyze only** to view compatible models, or **Analyze & install** to review and install the recommendation.
5. Setup downloads missing components and creates a desktop shortcut.

## How model selection works

The advisor estimates memory and disk requirements using model metadata, quantization and context settings. It avoids double-counting shared integrated GPU memory. Rankings are heuristic estimates, not measured benchmarks. Model behavior, licensing and actual compatibility vary.

## Build from source

Extract the downloaded source package. Go 1.23 or later is required. From the project directory on Linux or macOS:

```sh
go test ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags '-H windowsgui -s -w -X main.edition=universal' -o LocalAI_Universal_Setup.exe .
```

## Privacy and limitations

Hardware data is processed locally. The app contacts Hugging Face for public metadata and Ollama for installation and model downloads. Chat uses the local Ollama endpoint at `127.0.0.1:11434`. Community-modified models do not guarantee absence of refusals or accurate output. Review each model's license and model card. No weights are bundled. This project is not affiliated with Ollama or Hugging Face.

