# v4.6 comprehensive implementation audit

The complete continuation specification is preserved in
[specifications/v46-completion.md](specifications/v46-completion.md). The earlier
v4.6/continuation audits remain historical evidence, superseded by this document
and the final release's source/run verification record. Current stable is v4.5
until the gated publication completes; no previous release is overwritten.

## Source and architectural review

The existing Go application, native Windows wizard, browser Analyzer/Chat,
catalog/discovery, hardware ranking, profiles, history, attachments, reasoning,
benchmarking, routing, updater, tests, workflows, documentation and prior commit/PR
state were reviewed. Existing `development/v4.6` and draft PR #1 were continued.
No repository AGENTS.md was found; user-supplied project instructions were applied.

| Requirement group | Implemented behavior | Verification boundary |
|---|---|---|
| Standard compatibility | Existing paths/models/shortcuts/configs; existing backend preserved; model assignments retained per backend | Regression/native/runtime gates; no claim about every existing physical installation |
| Integrated llama.cpp | Official pinned CPU/Vulkan/Metal distributions; loopback key, readiness, bounded GGUF parser, streaming/cancel/benchmark, projector and model management | Real text and multimodal CPU gates; physical GPU variants unverified unless offload observed |
| Ollama alternative | Isolated portable runtime and app-owned Standard broker; external service ownership respected; automatic supported-platform archive bootstrap | Native real-runtime gates; host services not reconfigured |
| Portable install | Experimental warning before destination changes, directory selection/fallback, space/filesystem/permission preflight, direct selected-model download, launchers, persistent ID | Real installer/API/browser/package gates; physical media unavailable |
| Migration | Current-backend all/selective models, shared blobs/projectors, opt-in settings/memory/history, copy-only source, verified/resumable files and checkpoints | Unit and real directory tests; physical removal not tested |
| Hybrid memory | Independent local/portable records, session consent, one view/retrieval, UUID/revisions/fingerprints, deduplication and same-ID conflicts | A→B→A simulated stores, corruption/recovery/schema tests; no semantic-conflict perfection claimed |
| Memory operations | Search/create/edit/delete-copy/delete-available-copies/import/export/copy/move/resolve/restore; dates/origins/revisions | CAS/concurrency/failure tests; independent OS users/directories, not an app-account system |
| Chat persistence | Per-chat PC/USB menu, apply-only changes, verified copy before delete, journals/idempotency/revisions, exclusive explicit associations, independent/shared preservation | Storage/API/browser tests; disconnected computer copies explicitly excluded |
| Editor | Enter/Shift+Enter, IME/empty/duplicate guards and failed-draft retention | Browser fixtures and actual UI send |
| Lifecycle | Role/environment singleton, leases/grace, refresh/sleep handling, explicit cancellation/exit, process ownership and crash guardians | Unit, native pipe-loss and actual lifecycle/runtime checks |
| Safe removal | Coordinated app close and owned-runtime release; blocked or canceled operations; OS removal instruction | Application-controlled resources only; no OS-wide eject guarantee |
| Portable updates | Verified stage, schema gate, app/data snapshot, maintenance leases, startup health trial, rollback and interrupted recovery | Actual native helper/executable/data tests; unsupported future schemas rejected |
| Privacy/security | Loopback/session authentication, no cloud models/private external retrieval, host consent, source/integrity checks, bounded parsing, atomic writes and backups | Static/dependency/race/manual audit and tests; no anonymity/encryption/compromised-host claim |
| Localization | Ten languages, full risk notice, menu/confirmations/actions/statuses and localized error summaries | Catalog completeness and browser checks; exact OS/upstream diagnostics retained as technical details |
| Packaging/release | Five explicit targets, full/bootstrap/Standard/source/notices/checksums; fresh identities/no weights/data; gate before new stable publication | Actual ZIP/native acceptance and published-asset hash verification |

## Corrections made during the continuation

- Replaced stale chat writes with per-copy CAS tokens and stable, idempotent operation IDs.
- Added source/destination locks across memory moves; retained source until destination verification.
- Preserved explicit shared/autonomous memory references during chat moves; chat deletion preserves all memory by default and offers an unchecked opt-in with additional explicit selection for shared records.
- Added memory schemas 1/2 read compatibility, schema-3 backed-up revision upgrades, deleted-source provenance, quarantine, recovery and durable forgetting controls.
- Added resumable transfer prefixes, full hash validation and source-change detection.
- Added app/data rollback, interrupted update recovery and normalization of `v4.6` versus `4.6.0` release versions.
- Fixed native Windows integrated-install handoff losing the selected model.
- Fixed portable model installation following the Standard target; the portable child now owns the download.
- Removed a redundant second full write of app-owned downloaded GGUF weights; verified same-volume promotion is used.
- Added all-platform automatic Ollama extraction, bounded Zstandard support and the official Intel llama.cpp fallback pin.
- Fixed orphan-process risk after Unix owner crashes and idle sibling role runtime duplication.
- Added native Windows duplicate-instance coordination and a shared mutation lease for native installation.
- Preserved per-backend selected-model assignments and corrected misleading endpoint/version/device UI.
- Redirected Windows hardware-probe temporary files into portable storage.
- Replaced the initially selected vulnerable Zstandard dependency with v1.20.2; pinned build toolchain Go 1.27.5. Fresh govulncheck is required by CI.
- Removed the archival v4.5 publication path that could overwrite existing assets.

## Explicit scope limits

No optional encryption or automatic memory extraction is implemented. Memory and
history are plaintext. Retrieval is lexical and model-independent; same-identity
revision conflicts are detected, not all possible semantic contradictions.

Migration selects models belonging to the currently selected backend. It never
pretends arbitrary Ollama blobs are compatible llama.cpp models. A completed
portable destination is not overwritten by a new creation; import/download/update
operations manage it afterwards. Different platform launchers/runtimes must retain
their separate paths when sharing a portable data root.

Runtime repair/update uses this application's curated pin. It does not silently
follow an arbitrary new upstream runtime, modify drivers or update an external
Ollama service. Incompatible future data schemas fail closed. Publisher signing,
notarization and checksums from a common release channel have the limitations
explained in the README and notices.

Physical USB/power-loss and discrete GPU validation are unavailable. Native CI,
actual runtime inference, simulated cross-computer directories and cross-compilation
are separately identified. Queued or failed checks block publication rather than
being represented as successful verification. See [V46-VERIFICATION.md](V46-VERIFICATION.md).

## Recovered-workspace continuation, 23 December 2026

Original workspace contents, including unstaged and untracked files, were accessible again. A verified private tar archive of the complete repository and Git metadata was made outside the repository before edits. The old environment alias itself was unavailable; recovery is based on actual filesystem access, not an asserted VM restart. Remote ancestry was verified: f44f8c2 privacy fix precedes 0fa0d92 bounded guardian test; af25b7 is a later documentation checkpoint. No reset, clean, force push or overwrite of local files was performed.

The latest memory rules supersede automatic associated-memory deletion. See MEMORY-DELETION.md and the current checklist. Source changes require new native/package evidence; historical successes do not verify this continuation. Physical USB/GPU remain unavailable and are not represented as unit-test successes.


## Workspace disconnected again — 23 December 2026

Runtime source saved remotely: `1c57f7492f13509b7addebc6d1e36d40d7a57ff1`. Later local mandatory audit fixes are not consolidated. The final schema/selection patch did not execute because process creation failed with `409 environment_offline`. No merge/release is permitted yet. See [the current recovery checkpoint](RESUME-CHECKPOINT-2026-12-23.md) for precise evidence, dirty-source inventory and blocking findings.
