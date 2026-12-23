# Current checkpoint

See [23 December recovery and second-disconnection checkpoint](docs/RESUME-CHECKPOINT-2026-12-23.md). The historical report below is preserved; it is not the latest source state.

# Development checkpoint — environment offline

**TASK BLOCCATA. No v4.6 stable release has been published.**

## Authoritative remote state

- Branch: development/v4.6.
- Latest application/test source checkpoint: `0fa0d921f97c77f393393631725bdfcb39bcacba`.
- Privacy-isolation candidate: `f44f8c2444c4066a07baf4e14f3e11f5ead2e09a`.
- Earlier source with completed push validation: `fe4c8d10f396552cb4e8dfd99f8f9fad851d703d`.
- PR [#1](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/pull/1) remains open, draft and unmerged.
- Main/stable remains [v4.5](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/tag/v4.5).
- This checkpoint is documentation only; its commit must not be called a newly tested application source.

The development environment `ccarenv_b64_Y2NhcmVudl82YWE2ODM4OTk1ODQ4MTkxOGU4YzU2Nzk5Zjc2MDkwNA`
went offline. Execution returned `409 Conflict, environment_offline: Environment is not connected`.
The last attempted command failed before starting: the proposed always-prepared CPU
fallback/cache-reuse changes were **not** applied by that command.

## Confirmed verification and failures

Source fe4c8d1, push [run 51193212655](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/actions/runs/51193212655):
native Go tests/vet/race, native update/activation tests, cross builds, real llama.cpp
CPU inference/bootstrap and real Ollama bootstrap passed across Windows x64, Linux
x64/ARM64 and macOS Intel/Apple Silicon. Real Linux multimodal inference and
Standard Ollama ownership checks also passed. Apple Silicon reported GPU offload
unavailable and used CPU; this is not GPU validation.

That does **not** mean all acceptance gates passed:

- Package [run 51193212623](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/actions/runs/51193212623):
  Linux x64/ARM64 and macOS Intel extracted-package tests passed. Windows failed
  the no-host-data assertion after inference. Apple Silicon package acceptance was
  canceled, not passed.
- PR [run 51193221289](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/actions/runs/51193221289):
  Linux race testing failed `TestGuardedRuntimeStopsOnPipeLoss` because its immediate
  socket probe observed a socket before asynchronous child teardown completed.
- f44f8c2 redirects llama.cpp HOME/USERPROFILE/AppData/XDG/CUDA/Mesa cache paths and
  portable PowerShell temporary/profile directories into the portable environment.
  Standard PowerShell environment behavior is retained.
- 0fa0d92 changes that guardian test to require socket release within a bounded
  five-second deadline. It still fails if the child survives; it does not skip the
  ownership check.
- Those fixes need their own successful runs. Do not reuse fe4c8d1 results for them.

Fresh f44f8c2 runs were [validation 51200623452](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/actions/runs/51200623452)
and [packages 51200623614](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/actions/runs/51200623614).
Newer runs may exist for 0fa0d92; inspect actual current results.

## Unpublished workspace work — preserve before any reset

Workspace: `/workspace/scratch/1ae15bdceef2/repo`. It contains further changes that
were not uploaded before the environment disconnected. Their persistence cannot
be confirmed while offline. **Do not discard, reset or overwrite this working tree.**

The local Git baseline is a synthetic checkpoint, not a complete remote clone.
Compare file contents and preserve its diff before attempting Git operations.

Known unpublished groups include:

- Controlled explicit exit/cancellation; pause/resume and drive-loss handling.
- Pending chat-operation recovery UI; independent memory deletion controls and
  visible UUID/revision/creation metadata.
- Memory reference data injected as user-context data, not system instructions;
  localized error diagnostics and destination dialogs.
- Per-backend last-model preferences with backups.
- Version normalization for `v4.6` versus `4.6.0`.
- Versioned flat generation profiles (legacy schema 0 to schema 1 with exact-byte
  backup), future-schema rejection and ConfigSchema update-manifest/health checks.
- Runtime architecture/signature records, repair/promotion helpers and Standard
  app-managed Ollama provisioning without a global install.
- More complete host hardware diagnostics and portable Windows probe temp paths.
- Direct verified promotion of app-owned downloaded GGUFs, retained model notices,
  and other model-management fixes.
- New real browser/native screenshot and acceptance scripts.
- A gated stable publishing workflow scaffold and package privacy audit script.
- Rewritten README, Italian guide, verification matrix and comprehensive audit.

Many local tests had passed during these groups, including real CPU inference,
benchmark/cancellation assertions, selected portable installation, update success,
failed-health rollback and interrupted recovery. They were run at different local
source states. The last profile-schema test command's result was not collected
before disconnection. **Rerun all required tests on the final coherent source.**

The local browser could not be installed: its CDN returned 403. Native/real browser
verification must run in CI or another working environment; do not call it passed
locally.

## Resume in this order

1. Reconnect the same environment. Preserve and inspect all local changes first.
2. Fetch the current remote branch/PR/main/release metadata. Continue this branch;
   do not recreate the project or downgrade its version.
3. Reconcile remote fixes from f44f8c2 and 0fa0d92 into the local modified versions
   of llama_backend.go, main_windows.go, runtime_guardian_test.go and
   scripts/test-packaged-portable.cjs. Do not overwrite those local files wholesale.
   Preserve Standard OLLAMA_MODELS behavior in PowerShell; apply portable-only
   subprocess redirects. Apply equivalent redirects to any newly added hardware
   command helper.
4. Implement the last unexecuted CPU-fallback preparation: always prepare the CPU
   runtime for offline use before optional GPU preparation. Reuse verified cached
   runtime archives during migration. Do not overwrite user acceleration preferences.
5. Finish/review the local profile-schema changes, publish-workflow scaffold,
   notices/screenshot/verification-record collection, documentation links and
   requirement checklist. A prepared workflow is not a published release.
6. Run Go tests, vet, race and govulncheck using the current toolchain
   (`/workspace/scratch/1ae15bdceef2/toolchain-current/go/bin/go`, Go 1.27.5).
   Native build tests need that directory on PATH, not /usr/bin/go.
7. Push the coherent source with a branch-head lease. Require fresh native,
   actual-runtime, real browser, package-privacy and extracted-package acceptance
   on that exact source. Investigate Windows host-file names if isolation still
   fails; the package test now includes diagnostic relative filenames.
8. Complete the comprehensive audit and inspect actual screenshots/assets. Physical
   USB/SSD, power-loss and discrete GPU tests remain unavailable and must be labeled.
9. Only after required gates pass, mark PR ready, follow branch protections, merge,
   tag and publish stable with verified Standard/Portable/bootstrap/source/notices/
   checksums. Release is already authorized; no new routine permission is needed.
   Preserve all previous releases. Never call this task finished while critical
   requirements, failed checks or unpublished workspace changes remain.

## Latest observed CI update

Privacy candidate f44f8c2 package run 51200623614 subsequently passed the actual
extracted Windows package no-host-data/offline-inference/relocation test, along
with Linux x64 and Linux ARM64. macOS Intel was still running and Apple Silicon
was queued at this observation. This verifies the Windows privacy correction on
f44f8c2, not the unpublished local changes.

Guardian-test source 0fa0d92 has fresh push runs:
[validation 51201062825](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/actions/runs/51201062825) and
[packages 51201062903](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/actions/runs/51201062903).
At observation, native tests/race had passed Linux x64/ARM64 and macOS ARM;
other required jobs were still running/queued. Inspect the completed results
before making any later claim. The environment/filesystem blocker remains.
