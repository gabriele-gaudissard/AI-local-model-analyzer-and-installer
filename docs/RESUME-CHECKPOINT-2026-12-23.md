# TASK BLOCCATA — recovered workspace disconnected again

Date: 23 December 2026. Version: **4.6.0 development**.
Existing branch: `development/v4.6`. Existing PR: [#1](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/pull/1), still draft and unmerged.
Stable remains [v4.5](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/tag/v4.5).
No stable v4.6 publication or merge has occurred. The v4.6 tag was absent when checked.

**Do not release the current development artifacts. Mandatory audit fixes remain unpublished and unverified.**

## Actual workspace recovery

The original workspace contents became accessible and were inspected in place:
`/workspace/scratch/1ae15bdceef2/repo`, environment `6aa68389958481918e8c56799f760904`.
This was verified filesystem access, not an asserted restart of the unavailable old environment alias.

Before edits, a private, validated archive of the complete repository and Git metadata was created outside the repository. Staged/unstaged patches, untracked inventory, history and archive checksum were retained privately. No reset, clean, force push, clone-overwrite or untracked-file deletion was performed.

The local repository has synthetic checkpoint history rather than a full remote clone. Its last confirmed local commit is `a50120a`, mapping to remote source `1c57f7492f13509b7addebc6d1e36d40d7a57ff1`. There are later dirty/untracked changes. Do not equate the local commit SHA with the remote SHA.

## Source actually saved remotely

Remote ancestry was verified, not inferred:
`f44f8c2444c4066a07baf4e14f3e11f5ead2e09a` precedes
`0fa0d921f97c77f393393631725bdfcb39bcacba`, followed by documentation checkpoints
`29dee0e` and `af25b7b3b4aa1e43a14bd967725adc96c1904b85`.

The recovered prior work and this continuation were consolidated in three fast-forward source commits:

| Commit | Source group |
|---|---|
| `2e657fc8dee6399aae3e834f2527b2724ecf5ea8` | Recovered unpublished implementation; privacy/guardian corrections; opt-in chat memory deletion, real save/forget commands, schema 3, deletion controls, CPU-first preparation, docs/packaging |
| `16589e646ce11fa99901b4035b7e24ca9177a81d` | CAS before memory deletion, native rollback/forgetting checks, cross-language factual retrieval, extended browser tests, native screenshot harness correction |
| `1c57f7492f13509b7addebc6d1e36d40d7a57ff1` | Durable deletion acknowledgments, migration origin inventories without source modification, model-independent commands, actual deletion/forgetting captures, explicit macOS ARM runner |

**Last remotely saved runtime source: `1c57f7492f13509b7addebc6d1e36d40d7a57ff1`.**
Its tree is `0f717d7c51a452b2704bea907247f281c392f58c`.
Later checkpoint-only commits do not contain the latest local source fixes.

## Second disconnection, confirmed

The environment was marked offline again. A non-destructive Git status request failed with:
`409 Conflict, environment_offline: Environment is not connected`.

The last source-edit/test command also failed while querying exec-server capabilities, before process creation. Its proposed **schema-4 / retained-identity guard patch did not execute**. Do not assume those changes were applied. The last confirmed working-tree format before that attempted command was memory schema 3.

No post-disconnection file read, backup, diff, test or local commit was possible. Later dirty source is **not saved remotely**. The private archive taken before consolidation is not a backup of all these later edits.

## Verification tied to the published source

For source `1c57f7`:

- [Validation run 51293050822](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/actions/runs/51293050822):
  native Go/static/race/update checks passed on Windows x64, Linux x64/ARM64 and macOS Intel; dependency check and cross-build passed.
- Real managed llama.cpp CPU inference, streaming/cancel/reload and real memory save/opt-in deletion/forget API acceptance passed on **all five targets**, including macOS 26 ARM64.
- The Apple Silicon llama log explicitly says **GPU offload unavailable; CPU path used**. It also confirms actual portable selected-model download and inference. This is native CPU evidence, not GPU or physical-drive evidence.
- Real Ollama bootstrap passed Windows, Linux x64/ARM64 and macOS Intel in that run. Apple Silicon Ollama/bootstrap and native-test jobs were **cancelled**, not passed.
- Linux actual multimodal CPU inference and Standard owned-Ollama/coexistence tests passed.
- Actual browser UI screenshots and the extended synthetic-backend browser regression suite passed. These are separately identified in artifacts.
- [Package run 51293050663](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/actions/runs/51293050663):
  assembly/privacy/hash checks passed; extracted full-package acceptance passed Windows, Linux x64/ARM64 and macOS Intel. Apple Silicon package acceptance was **cancelled**.
- Candidate artifact `17645262876` contains 422261237 bytes and is tied to `1c57f7`. It is an Actions candidate, not a stable release.
- The extracted-package tests exercised bundled CPU inference with external downloads blocked, missing optional GPU fallback, Unicode relocation, shutdown and Windows host-data assertions.
- Native Windows actual-window capture passed after fixing the C# reference configuration. Later native-role/handoff changes below have not had this native test.

Local Linux checks before disconnection also passed Go tests/vet/race, govulncheck, actual update/failed-health rollback/interrupted recovery, role/tab lifecycle and real llama.cpp CPU/memory API scenarios at their respective working-tree states. These results must **not** be claimed for subsequent edits or the final release source.

Physical USB/SSD transfer, power loss and discrete GPU inference were unavailable. No claim is made for those categories.

## Later local audit fixes — not remotely consolidated

The following groups were edited after `1c57f7`. Several incremental Go/vet/Windows cross-build and local runtime checks passed while access existed, but there is no final coherent source commit or final native/package validation for this dirty state.

1. **Runtime privacy**: inspect pinned Ollama `v0.40.25/envconfig/config.go`; disable owned runtime MLX KV disk cache, readline history and request-body debug logs. Redirect inherited CUDA/Mesa/XDG state caches. External host services remain untouched.
2. **Memory repair/retrieval**: a corrupt ordinary record must not disable Chat initialization or the repair controls; preserve healthy retrieval. Corrupt deletion controls still fail closed. Load an ephemeral deletion index once rather than repeatedly rereading every control file for every record.
3. **Association/privacy**: preserve explicit memory destination even with conversation provenance; ordinary history autosave must not move memories. Explicit destination changes transfer only exclusive records. Shared/autonomous identities are not copied implicitly. Separate local-memory consent from history consent and preserve source if destination memory access is unauthorized.
4. **UI persistence state**: retain unapplied destination choices during message autosave; expose the limited local-memory scope; clarify session-only effects; allow local memory commands without an installed model.
5. **Native Windows lifecycle**: unify native and web Analyzer role locks; focus an existing native PID; hand off advanced tools instead of leaving duplicate Analyzer instances. Put PowerShell helpers/descendants in an app-owned Windows Job. Extended native capture script tests duplicate web launch and actual portable handoff.
6. **Bootstrap isolation**: persistent bootstrap working-storage identity; redirect helper/cache paths beside the launcher; reject unavailable bootstrap storage rather than recreating host fallback paths; prevent bootstrap Ollama use of host models/endpoint. Add actual extracted-bootstrap acceptance on all five targets. Bootstrap UI already restricts itself to portable preparation.
7. **Release safety/docs**: reject an existing v4.6 tag, verify resolved tag/main SHA before publication; update Italian/English guides and audit; actual new native/bootstrap checks remain required.

Important likely dirty/new files include:
`associated_memory.go`, `associated_memory_test.go`, `bootstrap_storage.go`,
`core.go`, `conversation_api.go`, `conversation_storage.go`, `chat.html`,
`extra_ui_locales.json`, `hardware_extras.go`, `lifecycle.go`,
`llama_backend.go`, `main_windows.go`, `memory.go`, `memory_api.go`,
`memory_commands.go`, `memory_deletion.go`, `memory_deletion_test.go`,
`memory_deletion_index.go`, `native_instance_windows.go`,
`native_instance_stub.go`, `portable_env.go`, `portable_subprocess.go`,
`standard_provision.go`, `standard_runtime.go`, `wizard_windows.go`,
`runtime_privacy_test.go`, package/publish workflows, documentation,
`scripts/capture-v46-native.ps1`, `scripts/test-suite.cjs`,
`scripts/test-llama-real.cjs`, and `scripts/test-portable-llama-bootstrap.cjs`.
This is a continuation inventory, not a substitute for a fresh Git status/diff.

## Blocking audit findings still to finish

- **Deletion selection integrity**: source-fingerprint exclusions can also affect an already existing unselected record with the same provenance. Preserve all known unselected identities and independently owned/shared records while blocking future reconstruction from excluded old sources. Use stable IDs/revisions, not timestamps.
- The proposed fix requires versioned deletion-control semantics, explicit compatible schema handling/backups and verified migration. A schema-4/control-schema-2 design was prepared, but its command failed before starting. Review and implement it safely; do not blindly assume it exists.
- **Logical versus physical scope in dialogs**: selections must clearly show that an identity may have multiple reachable copies/versions. Aggregate or explicitly enumerate targets so a selected local checkbox cannot silently erase an unselected shared version. Keep different independent identities outside the selected scope.
- Validate the new native role/handoff and helper-process code on Windows; cross-compilation is not native execution.
- Validate the new extracted bootstrap path, host-data isolation and automatic component/model preparation on all advertised platforms.
- Complete final-source screenshots, translations/errors, app/data rollback/schema recovery, concurrency, migration resumption, CPU offline fallback and comprehensive regression audit.
- Resolve/retry cancelled Apple Silicon gates on the final source; do not reuse older source passes.
- Preserve all earlier specifications. Optional encryption/automatic extraction remain unimplemented and are not claimed. Current memory/history are plaintext.

## Safe resumption procedure

1. Reconnect **the same environment** `6aa68389958481918e8c56799f760904` with its workspace intact. Do not create a replacement clone over it.
2. Read AGENTS instructions, Git status/branch/HEAD, staged and unstaged diffs and every untracked path. Make a new private full recovery archive plus patches before checkout/merge/rebase/synchronization.
3. Compare local `a50120a` and dirty files against remote source `1c57f7` and this checkpoint. The remote documentation checkpoint is newer than local Git history; do not pull it over dirty files.
4. Verify the last failed schema command made no changes; inspect actual record/control schema constants and tests. Complete the selection-integrity fix, logical dialog scope and all dirty groups coherently.
5. Commit verified source on the existing development branch using a checked fast-forward lease; keep backups, runtime downloads, models, private data and test working directories out of Git.
6. Run the entire native/runtime/browser/package matrix on that exact source and the actual final assets. Correct failures and repeat affected gates.
7. Only then mark PR #1 ready, follow repository protections, merge and run the gated stable publication. Download/verify the published assets and update stable links. Never overwrite/delete v4.5.

No additional release permission is required: the user already authorized stable publication once the criteria pass. The concrete blocker is unavailable workspace access plus unfinished/unverified mandatory audit corrections, not missing GitHub credentials.

**Do not write TASK FINITA until the stable release actually exists and all mandatory acceptance checks are satisfied.**
