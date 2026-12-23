# Persistent v4.6 completion checklist

Current continuation: 23 December 2026. Version 4.6.0 development, existing branch
`development/v4.6`, existing draft PR #1. Stable remains v4.5 until gated publication.
No repository AGENTS.md was found. All original local files were backed up outside
the repository before consolidation; no reset, clean or force push was used.

Remote ancestry was verified: `f44f8c2` -> `0fa0d92` -> `29dee0e` -> `af25b7`.
The current source incorporates the privacy and bounded guardian corrections,
recovered unpublished implementation, schema/profile fixes, offline CPU preparation
and the new memory deletion rules. Historical checks are not claimed for new code.

| Requirement | Actual implementation | Current verification / impediment |
|---|---|---|
| Workspace recovery | Same repository contents and synthetic checkpoint history accessible; full recovery archive, staged/unstaged/untracked inventory saved privately | Archive validated; old VM alias unavailable, no VM restart claimed |
| Integrated llama.cpp / Ollama | Pinned CPU + optional Vulkan/Metal; isolated Standard/portable ownership; bootstrap; GGUF/projectors/provenance | Real Linux x64 llama CPU/save/forget inference passed locally; new five-native CI required |
| Portable install/migration | Consent first, target checks, direct model download, selective verified copy/resume, platform launchers | Existing unit tests passed; new native/package/bootstrap gates required |
| Offline CPU | CPU provisioned before optional acceleration; preparation-cache reuse; bounded optional GPU attempts and CPU fallback | Source tests passed; extracted-package test now forces missing GPU with blocked network |
| Windows portable privacy | Reconciled f44f8c2; full subprocess HOME/AppData/cache/temp redirection including PowerShell probes/signature helpers | Prior Windows package passed; final package must repeat |
| Profiles/schema | Flat schema-0 compatibility, original-byte backups, schema 1 and strict unsupported-schema rejection | Local Go regression tests passed; native update/trial tests in progress |
| App/data update rollback | Verified stage, schema manifest, maintenance locks, snapshot, native trial, paired data/executable rollback and interrupted recovery | Local native Linux update/rollback/recovery passed; fresh five-native CI required |
| Hybrid memory / manager | Separate stores, explicit local consent, unified lexical retrieval, UUID/CAS/dedup/conflict UI, backup/quarantine/schema recovery | A→B→A simulated store tests and local regression suite passed; physical computers/USB unavailable |
| Chat memory deletion | Unchecked opt-in; preserve by default; exclusive association removal only with opt-in; shared versions explicit; deleted-source metadata | New unit/API tests and actual llama.cpp API acceptance passed locally; browser gate pending |
| Forget via composer | Anchored ten-language command forms, real local mutation, ambiguous record selection, no execution of quotes/attachments/retrieved data | API/parser tests and real llama.cpp acceptance passed; UI and other native targets pending |
| Reconnection/restore suppression | Durable deletion controls saved before tombstones; known-copy IDs; authorized reconnection; old-ID/source import/recovery suppression | Fault/restart/reconnection tests passed; unknown copies/external full-backup rollback cannot be controlled |
| Conversation destinations | Per-copy CAS/idempotency, copy+verify before source removal, pending operations, no silent fallback | Regression tests passed; final browser and disconnected-destination behavior still under audit |
| Lifecycle/processes | Per-role/environment singleton, leases/grace/sleep recovery, cancellation/exit, owned child guardians | Local Go/race tests passed; final native/runtime/package tests pending |
| Localization/UI | Ten languages; full risk notice, menu, memory choices and confirmations; failed drafts/IME | Catalog completeness and JavaScript syntax passed; actual screenshot/browser rendering pending |
| Packaging/notices | Five target Standard/full/bootstrap/source ZIPs, common notices, checksums/schema/source manifests, no weights/user data | Fresh packaged native/offline/Unicode/privacy acceptance required |
| Stable release | Gated main workflow checks exact source, runs native/runtime/package gates, draft upload and download byte/hash verification, refuses existing release overwrite | Not published or merged; cannot mark complete until all mandatory gates succeed |
| Physical GPU/USB/power-loss | Not performed; no claim of verification | Hardware unavailable; distinguish from directory simulation, native CPU and compilation |

Use the source SHA attached to each Actions run for all later results. The final main
commit must pass the release workflow itself. See docs/V46-VERIFICATION.md and
MEMORY-DELETION.md for contracts and the distinction between tests and hardware.

Source 2e657fc reached real llama.cpp CPU success on Windows/Linux x64/ARM64,
real Ollama bootstrap success on all five targets, Linux multimodal success,
Linux real browser screenshots and full packaged Windows/Linux x64/ARM64 offline
CPU/fallback/relocation/privacy acceptance. macOS native/llama/package jobs were
still queued when inspected. Windows Go/vet/race/update tests passed, then native
screenshot C# compilation failed because explicit assembly references suppressed
the default generic-collection references. The script now uses default references.
New source additionally extends browser memory deletion/forgetting checks, validates
conversation CAS before memory deletion, preserves forgetting through native update
rollback, and fixes UI labels observed in actual Italian screenshots. These changes
need fresh CI; no historical result is reused to mark the new source complete.

Source 16589e6 passed Windows native Go/static/race/update/screenshot checks,
Linux x64/ARM64 native checks, macOS Intel native checks, real llama.cpp CPU
on those four targets, real Linux multimodal inference and the extended browser
opt-in/forgetting tests. Apple Silicon macOS-15 jobs remained queued. The next
source requests the official macOS-26 ARM64 runner to exercise that target,
while retaining native Intel checks. New deletion completion acknowledgments
persist known-copy progress without retaining memory text; reconnection and
later disconnection cannot falsely restore a completed pending status.


## Workspace disconnected again — 23 December 2026

Runtime source saved remotely: `1c57f7492f13509b7addebc6d1e36d40d7a57ff1`. Later local mandatory audit fixes are not consolidated. The final schema/selection patch did not execute because process creation failed with `409 environment_offline`. No merge/release is permitted yet. See [the current recovery checkpoint](docs/RESUME-CHECKPOINT-2026-12-23.md) for precise evidence, dirty-source inventory and blocking findings.
