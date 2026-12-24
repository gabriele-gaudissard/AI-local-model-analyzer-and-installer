# Local AI Universal v4.6.1


## Platform availability

**v4.6.1 is published on the stable channel for Windows x64, Linux x64, Linux ARM64 and macOS Intel.** Its source is `074e9c0e80ecd06411ee702b3bf9e8ca49b8fc29`. All 21 required release gates passed. The published files were downloaded again and checked independently against their sizes, SHA-256 digests, source tree and third-party notices.

| Platform | Available version | Status | Download |
|---|---|---|---|
| Windows x64 | v4.6.1 | Stable | [Standard](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.6.1/LocalAI-Windows-x64.exe) · [Full Portable](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.6.1/LocalAI-Portable-Windows-x64.zip) · [Portable bootstrap](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.6.1/LocalAI-Portable-Bootstrap-Windows-x64.zip) |
| Linux x64 | v4.6.1 | Stable | [Standard](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.6.1/LocalAI-Linux-x64) · [Full Portable](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.6.1/LocalAI-Portable-Linux-x64.zip) · [Portable bootstrap](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.6.1/LocalAI-Portable-Bootstrap-Linux-x64.zip) |
| Linux ARM64 | v4.6.1 | Stable | [Standard](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.6.1/LocalAI-Linux-arm64) · [Full Portable](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.6.1/LocalAI-Portable-Linux-arm64.zip) · [Portable bootstrap](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.6.1/LocalAI-Portable-Bootstrap-Linux-arm64.zip) |
| macOS Intel | v4.6.1 | Stable | [Standard](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.6.1/LocalAI-macOS-Intel) · [Full Portable](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.6.1/LocalAI-Portable-macOS-Intel.zip) · [Portable bootstrap](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.6.1/LocalAI-Portable-Bootstrap-macOS-Intel.zip) |
| macOS Apple Silicon | v4.5 | Legacy: previous ARM64 executable | [Legacy v4.5](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.5/LocalAI-macOS-Apple-Silicon) |
| macOS Apple Silicon | v4.6 | In development | No approved v4.6 stable package yet |

Apple Silicon still needs approval of the remaining native runtime and full/bootstrap acceptance checks. Unassigned or cancelled runner jobs are not passed tests and do not by themselves establish an application defect. The verified Legacy download is an ARM64 executable from the previous Standard/Ollama installation flow; it does not contain the new v4.6 portable environment. Intel packages are separate and are not an implicit ARM64 replacement.

The initial stable release excludes macOS ARM64 binaries from its portable archives and update manifest. **Experimental** describes the Portable feature separately from platform release status. A newer release without an exact OS/architecture asset is not an installable update on that platform.

Stable v4.6.1 includes one coordinated updater for Analyzer and Chat. New installations check at startup and periodically, download verified compatible stable updates, and apply a prepared update on the next safe restart after both application roles close. Open **Automatic updates** in either web interface, or **Updates** in the native Windows analyzer, to change the shared settings or use **Check for updates**. Explicit preferences are preserved. No permanent updater service is installed.

Versions v4.5/v4.6 need an initial explicit compatible download to receive the new coordinator. Close both applications, run the new Analyzer from the installation location, and open Chat once to refresh its installed companion. Models and data do not need to be downloaded again. Apple Silicon keeps its compatible Legacy package; no Intel or unapproved ARM64 package is selected automatically. See [published v4.6.1 verification](docs/V461-PUBLISHED-VERIFICATION.md) for the actual native and published-channel tests.

A local model analyzer, installer and separate Chat application. New compatible installations use an app-managed **llama.cpp** runtime. Existing installations retain their working Ollama backend. Ollama remains available as an alternative; a global Ollama installation is not required for the integrated backend.

**Portable Mode is experimental.** Read the full warning before selecting a destination. Keep independent backups. The application does not encrypt memories or conversations at rest.

[Stable downloads](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/latest) · [Release verification](docs/V46-VERIFICATION.md) · [Italian guide](docs/GUIDA-ITALIANO.md) · [Technical audit](docs/V46-FINAL-AUDIT.md) · [Changelog](CHANGELOG.md)

The stable download link points to the published v4.6.1 release. Development branches and Actions candidates are separate from that release. Previous releases and their assets are preserved. See the [v4.6.1 published verification](docs/V461-PUBLISHED-VERIFICATION.md) and [original v4.6 verification](docs/V46-PUBLISHED-VERIFICATION.md).

## Editions and downloads

| | Standard | Portable — experimental |
|---|---|---|
| Application/settings | Existing per-user installation location | Selected portable root |
| Default new backend | Integrated llama.cpp | Integrated llama.cpp |
| Existing Ollama installation | Retained; external services are not stopped or reconfigured | Independent bundled runtime and model directory |
| Models | Existing model storage or app-managed GGUF storage | Portable root; selected downloads go directly to the drive |
| AI memories | Computer-local, optional | Portable by default; local access requires session consent |
| Chat history | Optional per conversation | PC, USB, both, or session only; independently configurable |
| Administrator privileges | Normal app use does not require elevation | Normal use does not require elevation on compatible mounts |

Approved stable assets are published separately for **Windows x64, Linux x64, Linux ARM64 and macOS Intel**. macOS Apple Silicon v4.6 packages remain development candidates. Use the executable matching the current OS and architecture. There is no universal executable.

The release workflow provides Standard executables, full Portable ZIPs with pinned CPU and supported Vulkan/Metal runtime variants, smaller bootstrap ZIPs, source code, third-party notices, SHA-256 checksums and an update schema manifest. **No model weights or user data are included.** “Full Portable package” means the application and runtime are included; prepare a model before offline chat.

## Install and prepare

On Windows, start the Standard executable to open the native analyzer. On Linux/macOS, launch the matching executable; the analyzer opens a loopback web interface. Analyze automatically or enter hardware manually, choose Standard/Uncensored and the intended use, then select a live-verified candidate.

For Standard installation, leave Portable Mode unchecked and install the selection. The new integrated runtime is prepared automatically. Use the separate Local AI Chat launcher/shortcut. Existing model catalogs, GGUF import, routing, profiles, reasoning, attachments, benchmarks, model management, export and update confirmation remain available.

For Portable installation:

1. Select **Portable Mode (USB flash drive / External SSD)** and read the experimental warning. “Continue anyway” authorizes only this operation; Cancel, closing the dialog and Escape make no destination changes.
2. Select an existing destination using the platform folder dialog, or enter its absolute path where a dialog is unavailable. The app creates its own `LocalAI-Portable` subdirectory; it never formats the drive or deletes unrelated files.
3. Select a verified model and choose **Install selected model**, or use **Create Portable Edition** to prepare a runtime and optionally migrate existing data.
4. Review estimated required space, available space, filesystem and permission checks before starting. Blocking errors cannot be bypassed by accepting the warning.
5. Wait for successful completion. Launch Analyzer or Chat from the resulting drive. The selected model is downloaded and verified on that drive; it is not first downloaded into host model storage.

The bootstrap ZIP requires Internet and keeps its working settings beside its launcher in `bootstrap-data`, rather than host AppData. Extract it to the storage location where those working files should remain. A full ZIP includes its runtime; first activation still requires the warning and assigns a unique installation ID.

Paths are resolved from the portable root. Changing its Windows drive letter, mount point, directory name, spaces or Unicode characters does not require rewriting model/config paths. The installation ID is independent of its path. A missing portable marker is an error, not permission to fall back to Standard storage.

## Migrate an existing installation

From Standard Edition, select Portable Mode and **Choose installed models**. Choose all or specific models from the current backend, and independently opt into settings/profiles, memories and chat history. Review space before copying. The original installation is retained.

Ollama manifests and every referenced blob are verified; shared blobs are copied once. Integrated GGUF registries, weights and attached projectors retain their identities. Ollama model containers are not assumed to be compatible GGUF files. Backend assignments and generation profiles are retained; changing backend never transfers memories or history.

For an interrupted new installation, select **Resume interrupted installation** and the same parent destination. Only a matching incomplete installation can resume. Partial transfers must match the source prefix and full content hash; changed sources and conflicting destinations fail safely. A completed installation is never silently overwritten. Preserve an erroring partial directory while diagnosing it; do not delete the original source.

See [recovery procedures](docs/GUIDA-ITALIANO.md#recupero-e-backup) for backups and interrupted operations. Runtime repair is separate from application/data updates and installs the runtime version approved by this application release. External host Ollama installations must be managed separately.

## Backends and models

llama.cpp is pinned to official **b13636**, with **b13170 for macOS Intel** because b13636 does not provide an official Intel archive. Portable Ollama is pinned to **v0.40.25**. Downloads are checked against recorded official asset hashes; runtime architecture is checked before execution. Available Windows Authenticode/macOS code-signature results are recorded in `localai-signature.json`; unsigned/ad-hoc components are not represented as publisher-signed. Application packages are not publisher-signed or notarized. See [third-party notices](THIRD-PARTY-NOTICES.md).

Windows llama.cpp also includes app-local Microsoft Visual C++ x64 dependencies, pinned separately in `windows_crt.json`. The bootstrap downloads the original Microsoft package and extracts verified DLLs without executing its installer, changing the Registry or installing global components. The full portable package includes those DLLs for offline CPU use; Windows 10/11 supplies the Universal CRT. Runtime repair can reuse a previously verified download offline. Missing dependencies without a cached package require Internet and are reported as an error. App-local Microsoft libraries are updated through runtime repair/application releases, independently of host Windows Update.

CPU mode is available. Vulkan variants cover compatible Windows/Linux GPU drivers; the development Apple Silicon runtime can use Metal. This does not constitute approval of a stable Apple Silicon v4.6 package. Automatic selection is provisional: actual offloaded layers determine the displayed device. GPU startup/download failure falls back to CPU with a warning. No drivers are installed or changed. GPU/VRAM detection can be incomplete on a particular driver; unknown available VRAM is shown as unknown, not invented.

GGUF v3 import validates bounded metadata, architecture information and chat template. Context capacity is capped against model metadata. Multimodal models need a compatible projector, attached explicitly. A GGUF language model is not interchangeable with its projector. Actual loading remains the compatibility authority; not every architecture/template/quantization or multimodal pair is supported.

Managed model updates show the source and download size, require confirmation, verify an immutable repository revision and SHA-256, and retain prior weights/metadata. Changed models require projector reattachment. Imported files require explicit replacement. Repository licenses/notices and model cards are retained when available; the model publisher's terms still apply.

## Memory and conversations

AI memory and chat history are separate stores. No conversation message automatically becomes a permanent memory. Enable memory explicitly and use the Memory Manager to create, search, edit, export/import, copy/move, delete or resolve records. Optional automatic extraction and at-rest encryption are not implemented.

In Portable Mode, the logical collection consists of the drive's memories plus this OS user's local memories **only when local access has been authorized for this session**. Disabling local access leaves those records on the PC. Nothing is synchronized automatically between locations. Destination choices are **Save to USB drive**, **Save to this PC**, or **Ask every time**; individual saves can override the default. Missing USB storage is never silently redirected to the PC.

The unified Memory Manager displays both origins, content, dates and expandable stable IDs/revisions. Origin text is visible and keyboard/touch accessible. Exact duplicates are retrieved once. Divergent versions of the same identity are flagged and excluded from retrieval until explicitly resolved. Different facts can coexist; this is not perfect semantic contradiction detection. Local lexical retrieval requires no embedding model or external service. Retrieved records are quoted reference data in user context, never promoted into system instructions. This reduces prompt-injection risk; it does not claim that every model will always obey the framing.

Example: on Computer A, local A1/A2 and portable U1/U2 form one collection. On B, only U1/U2 and authorized B-local records appear. Add B1 locally and U3 on the drive. Back on A, the collection is A1/A2/U1/U2/U3; B1 remains on B. Automated tests simulate independent local directories and a shared portable directory. This is not a claim of a physical USB transfer between real computers.

The chat-header **⋯** menu applies to the open conversation:

- **Save on PC** and **Save on USB drive** are independent. Changing a checkbox only prepares a change. **Update memory** applies conversation persistence; it does not move all AI memories.
- Moves save and verify the full destination before removing the source. Both locations share one chat identity. Subsequent completed messages follow the applied locations. Pending or partial operations are shown and must be resolved before further generation.
- Selecting neither destination requires confirmation. The conversation remains in this session only. Independent memories remain intact.
- **Delete chat**, the last destructive item, requires confirmation. **Also delete memory concerning this chat** is unchecked by default. Without it, AI memories are preserved and their deleted source is recorded. With it, exclusive associated memories are removed; shared or independent matching records require separate explicit selections. Only reachable chat copies are removed. Backups and disconnected copies may remain; global erasure is never claimed.

Explicitly associated memories carry conversation UUID references. Similar text alone never establishes ownership. The Memory Manager separately offers deletion of one physical copy or all currently available copies.

**Enter sends; Shift+Enter inserts a newline.** Empty/duplicate sends are blocked; IME composition and pasted multiline text do not trigger submission. Failed sends retain the draft.

## Sessions, storage and removal

Analyzer and Chat have independent roles and one web server per role/storage environment. Duplicate launches reopen the existing interface; native Windows analyzer duplicates focus the existing window. Browser heartbeats run every 10 seconds. Final-tab close events use a 15-second reconnection grace; missing close events expire after a 3-minute lease plus grace. Initial unopened interfaces time out after 2 minutes. Refresh and short reconnects retain the session. A detected computer-sleep scheduling gap grants existing tabs a new lease. Fully suspended browsers can still exceed the documented bounded timeout and require relaunch.

Generation, downloads and migrations are canceled or left resumable during controlled shutdown. App-owned runtime process trees are contained; private-pipe guardians also clean up after UI/broker crashes. Shared Ollama leases prevent duplicate engines; idle sibling llama.cpp roles release their loaded model before another loads. Unrelated host Ollama services are never terminated.

Use **Exit**, or **Close and prepare for safe removal** in Portable Mode. Wait for application shutdown, then use the operating system's safe removal procedure. This command does not eject the device or certify that other programs, drivers or the OS have released it. Sudden disconnection can still cause incomplete writes or filesystem damage.

Use a suitable external SSD for large models and sustained writes. FAT32/vfat destinations are rejected because of individual-file size limits. Choose a filesystem supported for read/write and execution by each intended host. `noexec` mounts, OS security policy, Gatekeeper, missing system libraries, incompatible CPU instructions and GPU drivers can prevent startup. No application can guarantee recovery after power loss, faulty media or a compromised host.

## Updates, privacy and verification

Automatic checks and downloads are enabled by default for new installations and can be disabled in the shared settings. Prepared application updates activate on the next safe restart after both roles close; manual update checks retain their confirmation flow. Standard and Portable updates download/verify first, freeze participating writers, snapshot compatible application data, keep the old executable, run a startup health trial, and either commit or restore both executable and data. Models are excluded from data snapshots and retained. Unsupported future memory/history schemas are rejected; an old executable alone is not used as a substitute for data rollback. See [update/recovery details](docs/GUIDA-ITALIANO.md#recupero-e-backup).

Portable-controlled settings, models, memory, history, logs, caches, temporary downloads, backups and update staging stay inside the portable root. Explicitly authorized local memory/history and user-selected exports are exceptions. The OS, browser, GPU driver or security software may independently retain traces, caches, paging files and logs. Memory/history are plaintext. There is no telemetry, mandatory account or network exposure by default. Interfaces bind to loopback and use session tokens; cloud/proxy Ollama models are rejected before chat. Checksums obtained from the same GitHub release channel do not provide independent publisher identity assurance.

Initial runtime/model preparation, catalog discovery and update checks need Internet. Chat, memory retrieval and saved-model use are local/offline after all required components have been prepared.

[Platform/test distinctions and remaining unverified hardware](docs/V46-VERIFICATION.md) · [Historical v4.5 guide](docs/archive/README-v4.5.md)

## Actual memory forgetting

Standalone composer commands such as `Remember that my name is Alex`, `Forget my name` and `Forget my address` use the local memory API. A saved fact receives an explicit conversation source even when chat history is off. Clear, narrow requests act directly; ambiguous requests open a record selection dialog with nothing preselected. Supported command forms cover the ten interface languages; this is a conservative command recognizer, not general semantic understanding. Use Memory Manager for other wording or mixed facts.

Quoted commands, attachments and retrieved content never trigger deletion. Confirmation reports actual deleted copy counts; it does not claim global erasure. Known disconnected copy identities remain pending. A deletion ledger blocks retrieval immediately, completes tombstones when authorized storage reconnects, and prevents ordinary import/backup recovery from reactivating forgotten records or the same excluded source. Separate historical messages, the open model context, external backups and uncontrolled copies are not erased. Start a new chat to remove old messages from the active context. No automatic chat reindexing or memory extraction runs.

Memory schema 4 reads schemas 1/2/3 without rewriting them; mutations retain recoverable prior revisions. Deletion controls and copy inventories contain IDs/fingerprints, not memory text. They move only among authorized stores to enforce an explicit deletion, never to synchronize private memory contents. Preserve the controls together with backups; restoring an entire external backup that predates a deletion cannot be controlled by the app. See [memory deletion acceptance](docs/MEMORY-DELETION.md).

## Actual application screenshots

The published [stable screenshot bundle](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/download/v4.6.1/UI-SCREENSHOTS.zip) accompanies the verified release. It contains actual web Analyzer/Chat and native Windows captures, including portable consent/destination/progress, runtime status, memory origins/conflicts, optional memory deletion, forgetting scope and safe removal. Source/run evidence accompanies the captures; temporary directories simulate PC/USB storage. These images are never substitutes for physical USB or GPU tests.

App-owned Ollama disables persistent KV disk caching, readline history and request-body debug logging. It overrides portable CUDA/Mesa/XDG cache paths rather than inheriting host destinations. Existing external Ollama services remain under their owner's configuration; their independently controlled caches are outside the app's deletion guarantees.

On Windows, advanced portable tools hand off the native Analyzer role to the web
Analyzer; they do not leave a second Analyzer session running. New associated
memories respect their explicit destination. Ordinary chat autosave does not move
them. Explicit destination changes transfer exclusive records only, and host-memory
access remains separately consent-gated. Shared/autonomous memories are preserved.

### Portable launcher recovery and model deletion

New portable installs use a visible native launcher plus a hidden `.local-ai` internal folder. **Restore Launcher** inside that folder restores a missing launcher offline without reinstalling models or changing user data. Existing portable layouts can be migrated with recovery. Each installed model has its own confirmation-based deletion control; shared files and unrelated data are preserved. Read [launcher, migration and model-deletion instructions](docs/PORTABLE-LAUNCHER.md) before recovery. Hidden does not mean encrypted or impossible to delete.
