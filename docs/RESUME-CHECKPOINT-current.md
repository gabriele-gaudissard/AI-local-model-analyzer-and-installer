# Development continuation checkpoint — 23 December 2026

This supersedes the environment-offline checkpoint c09690b. The original workspace
was accessible and its complete dirty repository/Git metadata was privately archived
and verified before edits. No reset, clean, blind pull, force push or parallel
reimplementation was used. Synthetic local ancestry remains distinct from GitHub.

Remote development source progressed c09690b → f47e7c2 → 64f4cf79. Subsequent source
commit in this file's history contains the native-Analyzer coexistence fix and
browser technical-error assertion correction. PR #1 remains the relevant PR;
existing stable v4.5 is unchanged until all release gates pass.

## Consolidated implementation

- Preserved recovered privacy/bootstrap/process-ownership/association changes.
- Schema-4 memory records read 1/2/3; schema-2 forgetting controls migrate legacy
  controls with backups. Selected stable IDs determine deletion, never common
  provenance or content similarity. Excluded sources prevent recreation separately.
- Chat deletion retains memory by default. Opt-in lists stable identities, contents
  and reachable physical copies; exclusive records can be deselected, independent
  and shared matches require explicit selection. Natural forgetting uses real APIs.
- New portable installs/packages: visible native launcher and hidden `.local-ai`;
  Windows Hidden attribute, dot-directory elsewhere. Independent Restore Launcher
  validates and repairs offline, refuses foreign files and preserves models/data.
- Legacy layout migration snapshots data, drains roles/engines, fences launches,
  renames only app-owned paths and resumes after interruption. Unknown files and PC
  data remain untouched. Incomplete install finalization is recoverable.
- Paired app/data/visible launcher/Restore/layout update snapshots and rollback.
- Per-installed-model deletion confirms exact backend/copy, protects shared weights
  and projectors, blocks invalid registries/stale revisions, cancels owned generation
  only after consent, clears active assignment and journals partial cleanup.
- Chat reports JSON partial errors before any success UI. Dynamic UI translation
  completeness test and missing ten-language translations added.
- Native Windows Analyzer role has no inference-release HTTP endpoint; its marker
  must not block Chat inference. Unit and actual native-window+runtime CI coverage.

## Evidence and remaining release gate

Local Linux Go/vet/race, actual llama.cpp inference/stream/stop/memory save/forget,
actual model deletion during generation, integrated bootstrap/direct portable model
download, executable restore/open/Unicode relocation, migration/resumption and
paired native update success/failure/interruption passed during development.

f47 source validation run 51324506460 completed successfully across all five native
runners, real llama.cpp and real Ollama bootstrap, multimodal, dependency scan,
Standard ownership and actual browser screenshots. Its full extracted package
restore/offline inference passed on Windows/Linux; bootstrap test incorrectly
expected HTTP rejection for a streamed JSON error. This harness was fixed.

64f4cf79 runs: validation 51325882500 and packaging 51325882355. Linux browser test
reached model-deletion retry but inspected the summary instead of the separately
exposed technical error. The follow-up corrects the assertion. Do not mark a failed,
queued, canceled or superseded run as final-source verification.

Required next: fresh full five-target source/package/native/bootstrap/runtime and
browser gates on the head commit; inspect actual screenshots and artifacts; final
requirements/security/data/privacy audit; ready/merge PR per protections; run gated
main publication, then verify the actual uploaded stable release hashes and links.
No physical USB, power-loss, transfer between physical computers or discrete GPU
verification is claimed. Native CPU, cross-builds and directory simulations remain
separate evidence categories. Never publish known-blocking failures or overwrite
existing stable assets. Stable publication is already authorized after these gates.
