# AI Local Model Analyzer and Installer

**Find the right local AI model for your hardware — and install it without using a terminal on Windows.**

Local AI Universal v4.5 is a cross-platform model advisor and graphical installer for Ollama and GGUF models. It replaces v4.4 as the current version. Windows retains the native interface; macOS and Linux open a local browser-based interface from a single executable.

## Download v4.5

| Platform | Architecture | Single executable |
| --- | --- | --- |
| Windows 10/11 | x64 | [LocalAI-Windows-x64.exe](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.5/LocalAI-Windows-x64.exe) |
| macOS | Apple Silicon (ARM64) | [LocalAI-macOS-Apple-Silicon.zip](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.5/LocalAI-macOS-Apple-Silicon.zip) |
| macOS | Intel (x64) | [LocalAI-macOS-Intel.zip](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.5/LocalAI-macOS-Intel.zip) |
| Linux | x64 | [LocalAI-Linux-x64.zip](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.5/LocalAI-Linux-x64.zip) |
| Linux | ARM64 | [LocalAI-Linux-arm64.zip](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.5/LocalAI-Linux-arm64.zip) |

[Latest release and raw executables](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/latest) · [SHA-256 checksums](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.5/SHA256SUMS.txt) · [v4.5 source ZIP](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.5/LocalAI-v4.5-source.zip)

Links become available after the v4.5 build and release workflow succeeds. Each macOS/Linux ZIP contains one executable; raw binaries are also available on the release page.

## Features

- Automatic or manual CPU, GPU, RAM, dedicated VRAM, CPU core and disk configuration.
- **Model type** dropdown: **Standard** (default) or **Uncensored** (community-modified models).
- 83 standard catalog entries and 75 community-modified entries (158 built in); 21 candidate quantizations. Up to 120 additional public repositories per selected model type are discovered dynamically on each analysis. Availability is checked live; unavailable files are excluded from verified installation.
- Recommendations for everyday chat, coding, reasoning or creative writing, with Speed, Balanced and Capability priorities.
- Analyze without installing; select a verified candidate to download through Ollama.
- Downloaded GB / total GB, percentage, speed and estimated remaining time.
- Personalized saved generation profiles for daily use, coding, reasoning and creative writing, with hardware-fitted context, output budget, sampling and CPU thread count.
- Local chat with streaming, stop, new conversation, optional reasoning and CPU-only generation. English commands: /help, /new, /settings, /save, /stop.
- Persistent chat launchers: Windows desktop shortcut, macOS Desktop .command, Linux application-menu entry and desktop shortcut when available.
- Native Windows UI; local browser UI for macOS and Linux (no cloud UI server).

## Screenshots

<!-- v4.5-screenshots:start -->
Actual screenshots of v4.5 running on GitHub-hosted test systems. No reconstructed UI images. Hardware and model availability reflect the test environment.

![Windows — hardware advisor and model type](docs/v4.5-screenshots/hardware-advisor.png)

![Windows — actual model analysis](docs/v4.5-screenshots/model-results.png)

![Windows — actual download progress](docs/v4.5-screenshots/download-progress.png)

![Local AI Chat — actual running interface with simulated local test model data](docs/v4.5-screenshots/chat-application.png)

![Linux — actual Italian interface](docs/v4.5-screenshots/linux-italian.png)

![Linux — actual local application](docs/v4.5-screenshots/linux-advisor.png)

![Linux — Uncensored selected](docs/v4.5-screenshots/linux-model-type.png)

![Linux — actual analysis result](docs/v4.5-screenshots/linux-results.png)
<!-- v4.5-screenshots:end -->

## Getting started

### Windows

Run the EXE, enter or auto-detect your hardware, choose Model type, Primary use and Priority, then analyze and install a verified recommendation. The existing Windows setup can install Ollama and create the desktop shortcut.

### macOS and Linux

1. Download the matching ZIP and extract the single executable.
2. Install Ollama from [the official website](https://ollama.com/download) if it is not already installed.
3. Launch the executable. If needed, use the terminal in the extracted directory:

```sh
chmod +x LocalAI-macOS-Apple-Silicon
./LocalAI-macOS-Apple-Silicon
```

Replace the filename with your architecture's executable. On Linux, a file manager may also offer an executable permission setting. The app opens a browser window at a randomly selected loopback port and prints its URL if automatic opening fails. Keep the executable running while using the app; close the launcher process to stop the interface. After installing a model, the app copies itself into the per-user configuration directory and creates a persistent chat launcher. Linux desktop environments may require marking the launcher trusted; the application menu entry is also provided. On macOS the .command launcher opens Terminal and the local chat in the browser. Use Create / repair chat shortcut to recreate it. An existing Ollama service may continue running independently.

Apple Silicon uses unified memory, so the hardware estimator conservatively counts it once as system RAM. Linux automatically detects NVIDIA VRAM when nvidia-smi is available; other GPU memory can be entered manually. Intel Mac discrete VRAM can also be entered manually. Ollama determines actual GPU support.

## Automatic generation profiles

| Primary use | Temperature | Top-p | Top-k | Repeat penalty |
| --- | ---: | ---: | ---: | ---: |
| Daily use | 0.60 | 0.90 | 40 | 1.05 |
| Coding | 0.20 | 0.90 | 30 | 1.05 |
| Research / reasoning | 0.45 | 0.95 | 40 | 1.05 |
| Creative writing | 0.85 | 0.95 | 60 | 1.10 |

The context is limited by the hardware fit (2K–16K), output budget depends on context and priority, and CPU threads are estimated from logical cores. These are conservative starting settings, not measured optimum values. They are stored in the app configuration and applied to every chat request; they do not overwrite global Ollama model settings. Type `/settings` in the chat to see the saved profile.

## Two separate applications in v4.5

**Local AI Analyzer** is the downloadable executable for hardware analysis, catalog search, model installation and local GGUF import. Windows retains the native advisor; Search catalog opens the extended local browser advisor. Linux and macOS use the local browser advisor.

**Local AI Chat** is installed per user at the existing stable chat executable location (Windows: LocalAI.exe, Linux/macOS: LocalAI-Chat). The analyzer checks for the same binary or an already recorded current/newer version, reuses it and repairs the existing shortcut instead of creating duplicates. A previous version can be upgraded in place. If a running older binary cannot be replaced, close it and retry the shortcut installation. Models, per-model settings and chats are shared through local storage; installing a second model does not install a second chat app. Open Local AI Chat starts a separate process and a loopback-only browser interface on all three platforms. Chat can also launch a separate analyzer process. It is not a native macOS .app bundle.

Chat lists installed local models, switches among them, updates or deletes a selected model after confirmation, and has editable per-model generation settings, optional local plaintext history and text export, safe basic Markdown/code rendering, text and small JPEG/PNG attachments for vision-capable models, optional heuristic model routing restricted to matching known model types, benchmark metrics and a measured thread-count suggestion, on-demand hardware/loaded-model information, and profile backup/restore. The chat interface exposes the existing Ollama OpenAI-compatible loopback endpoint rather than adding a second network-facing API. Ollama release links are available; automatic updates apply to Local AI, not Ollama itself.

Manual catalog search uses the selected hardware, type and priority and checks live single-file GGUF metadata. GGUF import accepts an absolute local path and a new model name; the file is hashed and streamed to the local Ollama blob API. Multi-file GGUF and unsupported architectures are not guaranteed. The app does not download the model twice if Ollama already reports it. Imported/external model compatibility and template quality depend on Ollama.

History is opt-in and stored as local plaintext, with images excluded from persisted history. Backups contain model profiles, not model weights or conversations. Large advanced context values can exceed memory. Routing is a simple keyword heuristic, not a separate AI classifier. Benchmark results depend on warm-up, workload and hardware; suggestions are never silently applied. The model manager excludes known cloud model tags and checks remote metadata before chat. A local Ollama installation and compatible model are required. No publisher-signed update manifest or native Mac runtime test is claimed.

## Automatic application updates

On launch, Local AI checks the latest stable GitHub release. When a newer version is available, it asks before downloading the correct executable for the current OS and architecture. The download must match the published size and SHA-256 checksum, and must be a Local AI Go binary. A separate updater replaces the executable, keeps a backup in the update staging directory and restarts the same advisor/chat mode. A manual Check for updates button is also available. No update is installed during model download or generation. A release must have its executable and checksum asset available; if not, retry later. Updates need write permission to the current executable's folder and never request administrator privileges. Checksums protect against corruption, not a compromised publisher account; publisher signing limitations still apply.

## Languages

English (default), Italian, Spanish, French, German, Portuguese, Russian, Simplified Chinese, Japanese and Hindi. Select a language in the advisor or chat. The choice is stored locally in the per-user configuration directory and restored on the next launch. Applying a different language restarts the current screen; export any chat first if needed. The catalog is embedded and works offline. Application labels, preferences, installation states, progress, common application errors, updater messages and command descriptions are localized; model identifiers, technical units, slash command syntax, generated model responses, and diagnostic text from external tools remain in their original form. Native operating-system dialog buttons follow OS settings.

## Signing and verification

- Windows: the build supports Authenticode when a legitimate publisher PFX certificate is configured; otherwise it is unsigned. An unsigned build may trigger SmartScreen. A signature is not a guarantee of safety.
- macOS: build workflow cross-compiles both architectures and applies ad-hoc signatures using a pinned rcodesign release. The embedded SHA-256 CodeDirectory page hashes are checked on Linux; Apple's native verification and Gatekeeper are not tested. This is **not** Apple Developer ID signing or notarization, so Gatekeeper can still warn or block.
- Linux: SHA-256 checksums are provided, not a publisher signature.
- Verify a downloaded file against the SHA-256 manifest. For example, on macOS run `shasum -a 256 FILENAME`, on Linux `sha256sum FILENAME`, and on Windows PowerShell `Get-FileHash FILENAME -Algorithm SHA256`.

Do not disable operating-system security checks globally. Full publisher signing/notarization requires credentials from the appropriate certificate authority or Apple Developer Program.

## Reliability and privacy improvements in v4.5

- Up to three automatic retries for interrupted model pulls and transient connection/server failures, with 2/5/10 second backoff. Ollama handles reusable partial layers. Invalid requests, unsupported models and disk errors are not intentionally retried.
- Local chat requests never follow HTTP redirects. Settings are written atomically, and invalid or missing saved settings no longer silently select a different model when opening chat.
- Installed Ollama metadata can lower the context limit and correct reasoning support when available. Hardware estimates remain heuristics. Linux hardware detection also uses detected available system RAM for the initial recommendation.
- Chat requests retain recent complete turns within an approximate context budget, reserve output space and reject oversized new prompts instead of silently cutting them. The budget is an estimate, not the model tokenizer.
- Type /save to export the visible chat as a UTF-8 text file in the per-user configuration directory. Exported chats are local plaintext; no automatic chat logging.
- Successful GGUF metadata checks are cached in memory for ten minutes; the chosen file is checked again before a new download. Catalog availability remains subject to change.
- Added regression tests for retries, configuration validation, context handling and model capabilities.

## Model selection

Dynamic discovery uses the public Hugging Face GGUF catalog, searches known publishers for Standard and explicit modification markers for Uncensored, rejects gated/private or non-chat listings, estimates parameter count and deduplicates repository IDs. At most 120 additional repositories per selected type enter the bounded live metadata scan. Discovery is best effort; the built-in catalog remains available if the Hub is unavailable. Model names, metadata and quality scores are not independent certification; only unambiguous supported single-file GGUF quantizations are eligible for verified installation. Newly discovered models default to reasoning off because chat templates differ.

The advisor estimates memory and disk requirements from model metadata, quantization and context length. It avoids double-counting integrated GPU memory. Rankings are heuristics, not measured benchmarks. A Standard model is not intentionally modified to remove refusals; Uncensored denotes community modifications, not a guarantee of any specific behavior. Check model cards, licenses and intended use before downloading. Only live-verified GGUF file variants can be installed from the advisor.

## Build from source

Go 1.23 or newer. From the project root:

```sh
go test ./...
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags '-H windowsgui -s -w -X main.edition=universal' -o LocalAI-Windows-x64.exe .
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o LocalAI-Linux-x64 .
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -o LocalAI-macOS-Apple-Silicon .
```

Change GOARCH for Intel Mac or Linux ARM64. The v4 workflow tests shared Go code on Windows/Linux, cross-compiles macOS and attempts actual Windows/Linux UI captures. Native macOS runtime testing and screenshots require a macOS runner. This is not a substitute for end-to-end testing on every physical machine.

## Privacy and limitations

Hardware data is processed locally. The app requests public metadata from Hugging Face and uses the local Ollama endpoint at `127.0.0.1:11434` for model downloads and chat. The portable UI binds only to loopback and uses a random session token for its API. Initial installation and metadata checks need internet access; installed models can chat offline. No model weights are bundled. This project is not affiliated with Ollama or Hugging Face.

## v4.6 Portable & Hybrid Memory (development branch)

The experimental v4.6 branch is **not a stable release**. See [the release gate and
implementation audit](V46-AUDIT.md) before trying the new functionality. The v4.5
release remains the recommended stable version.

The experimental Windows x64 bootstrap is exposed from the native Analyzer's Portable
Mode checkbox, which opens the web Analyzer's destination selector. Choose an existing
writable directory on an NTFS or exFAT drive with sufficient free capacity. The installer
creates a new `LocalAI-Portable` folder, downloads and verifies the pinned official
Ollama runtime, optionally copies installed models/settings/history/memories selected in the form, and opens the new portable Analyzer. Select a model in that Analyzer. The original host installation is not deleted. Interrupted bootstrap attempts retain the incomplete folder; inspect or remove it manually before retrying.
Do not disconnect the drive while an installation, download, or session is still active.
Do not use the development build with valuable data without an independent backup.

Persistent memory is opt-in. The Memory Manager provides explicit creation, editing,
deletion and verified copy/move; portable mode defaults to USB memory. Access to PC
memory requires session-specific authorization. Memory is independent of chat history
and does not require another model or an external service. Memory and history are
plaintext; do not assume encryption or protection from a compromised computer.

### Continued v4.6 work: integrated llama.cpp and per-chat destinations

See [CONTINUATION-AUDIT.md](CONTINUATION-AUDIT.md) for the current release gate.
New compatible installations select the integrated llama.cpp CPU backend. Existing
installations retain Ollama until the user changes Backend. Runtime preparation
downloads a pinned official binary archive and verifies its SHA-256; no manual
compiler or global Ollama installation is required for the integrated backend.
The current automatic runtime targets are Windows x64, Linux x64/ARM64 and
macOS Apple Silicon. Compilation of another target does not establish runtime support.

In Chat, open the three-dot menu next to the conversation heading. PC and USB
checkboxes are independent. “Update memory” applies conversation persistence only;
the separate Memory Manager continues to manage independent AI memories. A
destination change first writes and verifies the full conversation, then removes
deselected reachable copies. Failed operations remain pending for an explicit retry.
Choose neither location to keep the conversation only in this session after
confirmation. “Delete chat” confirms deletion of reachable copies; backups and
copies on disconnected computers can remain. Messages subsequently follow the
applied destinations.

Enter sends, Shift+Enter inserts a newline. Failed inference preserves the draft.
Memory Manager also exposes recovery of valid backups, quarantining corrupted
current records rather than discarding them. All these JSON stores remain plaintext.

Portable setup displays an experimental notice before requesting a destination.
CPU runtime, GGUF, settings and portable data stay under the selected folder.
After preparation, local inference works offline. Catalog lookup, initial downloads,
runtime repair and update checks need Internet. GPU inference, portable automatic
update/rollback and complete localization remain release blockers described in the audit.
