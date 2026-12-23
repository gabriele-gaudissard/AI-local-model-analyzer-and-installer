Local AI Universal v4.6 adds an integrated llama.cpp backend, retains Ollama compatibility and introduces an experimental Portable Edition with independent local/portable AI memory.

- Portable preparation, selected-model downloads, selective/resumable migration and platform launchers.
- Unified Memory Manager, explicit destinations, revision conflicts, backup/recovery and bounded local retrieval.
- Per-conversation ⋯ persistence menu, verified moves, confirmation before deletion and preservation of independent/shared memories.
- Chat deletion keeps AI memory by default, with an unchecked opt-in and explicit shared-record selection. Standalone save/forget commands perform real local operations, with clarification, durable deletion controls and authorized reconnection.
- Enter/Shift+Enter editor behavior, controlled web lifecycle, duplicate-instance protection and owned-runtime cleanup.
- Portable application/data update snapshots, startup health trial, rollback and interrupted recovery.
- Ten-language risk notice, actions and error summaries; native Windows analyzer retained.

Portable Mode remains **Experimental**. No at-rest encryption or automatic memory extraction is claimed. Physical removable-storage, power-loss and discrete GPU validation were not available. Exact native/runtime/package results are recorded with the source commit and publication run; compilation is not treated as native validation.

Choose the package matching your OS/architecture. Full Portable packages contain application/runtime, not model weights. Bootstrap and initial model preparation need Internet. Offline local chat is available after preparing the required components. Existing installs retain their backend and data; no global Ollama installation is required for the integrated backend.

Read the README, Italian guide, technical audit and third-party notices. Use the OS safe removal procedure after application shutdown. Existing v4.5 assets are preserved. Application packages are not publisher-signed/notarized; archive checksums do not provide independent publisher identity assurance.

New portable installations use one visible native launcher and a hidden `.local-ai`
internal directory. **Restore Launcher** independently repairs the launcher offline
using a verified internal payload; it does not reinstall models or reset user data.
Legacy flat layouts have a recoverable migration. Per-model deletion controls
confirm the exact backend/storage copy, protect shared files and allow cleanup
retry. Memory erasure is scoped to stable selected identities, with individually
reviewable chat-associated selections and separate source-exclusion controls.
