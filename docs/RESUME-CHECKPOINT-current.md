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

## Latest verification boundary (follow-up to 26f850b)

Confirmed remote source 26f850b64e123cfbee491394789d9effe9f992a7 contains all functional
changes. Its validation run is 51329902822; packages run is 51329903001. Exact full
Windows/Linux x64 packages passed consent, offline repair/open, bundled CPU/fallback,
relocation, privacy and extracted bootstrap/direct-model inference. Windows native
and Apple Silicon native tests, real Windows/Linux x64 llama.cpp and real Ollama
Windows/Linux x64/ARM64 jobs passed. Other jobs were still queued or failed; do not
convert this partial set into all-platform success.

Several failed real-runtime/UI jobs received repeated upstream Hugging Face HTTP
504/timeouts for public model downloads, across more than one file. Q4_0 was verified
locally and adopted as the small fixture; hashes remain mandatory. One ARM native
push test failed during guardian-fixture readiness, while the same-source PR native
job passed. A rerun was correctly refused while the enclosing run was still active.
The follow-up source in this checkpoint's commit adds actual native layout migration
and richer bounded guardian/installer diagnostics. Linux local native migration and
eight guardian race repetitions pass. Required next: finish/rerun exact-head gates
when upstream downloads/runners permit, inspect final screenshots and packages,
then ready/merge PR #1 and run exact-main stable publication. Keep the existing v4.5
stable release; no v4.6 publication or merge is claimed at this checkpoint.

## Executor outage and remote-only test follow-up

The executor is offline again. Last successful local status was clean at synthetic
commit fe11791, mapped to remote e933fc9c4e8df9ec596444ae29be4383681fc02c.
All recovered application changes were already uploaded. The validated private
archive remains outside the repository. Do not reset, clean or blindly pull the
local synthetic history when access returns.

On e933fc9: all five native jobs, four real llama.cpp targets, all five real Ollama
bootstrap targets, real Linux multimodal/Standard ownership/security/cross-build
and four full/bootstrap package targets passed. Apple Silicon real llama initially
failed before inference on repeated public-model HTTP 504; its one rerun started.
Apple Silicon package acceptance was canceled while queued, without execution
logs; one rerun was requested. These are not successes.

The separate PR Linux screenshot job twice failed its intermediate integer-percent
capture assertion, although installation completed and the push browser job passed.
This commit changes scripts/capture-v46-real.cjs to observe genuine partial byte
counts before starting, with controlled slow browser loopback transport. It keeps
actual downloads/inference and installation-error assertions. Audit/checklist
describe the condition. JavaScript syntax was checked in the tool executor;
actual browser/native/package checks must run on this successor commit.

These test/docs edits were saved directly to the existing GitHub branch using
expected-head fast-forward, not written to the offline local checkout. Reconcile
them explicitly against the local synthetic mapping after access returns.
Next: inspect new exact-head Actions results and actual screenshot/package
artifacts; fix reproducible failures, finish the audit, then ready/merge PR #1 and
verify exact-main stable publication. No merge/tag/release is claimed here.

## Archival workflow correction

Before merge, two old automatic workflows were found to threaten release
preservation/source stability: publish-v3.yml could overwrite old assets and push
generated binaries; capture-screenshots.yml could commit generated images to main
during exact-source publication. Both are now manual read-only artifact workflows,
matching the already archived publish-v4.yml. release_policy_test.go guards against
regression and preserves mandatory current v4.6 publication verification.

This successor changes only those two workflows, the policy test and the three
audit/checkpoint/checklist documents. Together with 5d93ec0, remote-only changes
relative to offline local fe11791/e933fc9 are seven files: the two workflows,
release_policy_test.go, scripts/capture-v46-real.cjs, COMPLETION-CHECKLIST.md,
docs/V46-FINAL-AUDIT.md and this checkpoint. No local recovery/synchronization
of these edits is claimed.

5d93ec0 PR validation passed on all five native targets, including corrected real
browser captures and restore/migration/update. Its push runtime and package gates
passed on Windows/Linux x64/ARM64/macOS Intel; all five Ollama bootstrap targets
passed. Remaining push macOS jobs canceled while queued were retried once; real
Apple Silicon inference started. Apple Silicon package acceptance canceled while
queued and was retried once. These statuses are historical, not verification of
this successor. Finish exact-head checks, then ready/merge the existing PR and
verify the exact-main gated publication. Preserve old releases and the offline
workspace; do not reset/clean/blind-pull synthetic history.

## Publication token scope correction

The publish job downloads screenshot artifacts and queries completed gates.
It now explicitly has actions:read in addition to contents:write, as required
for authenticated artifact download. A regression test checks the publish job's
own permission block. Application functionality is unchanged.

This is another remote-only fast-forward. There are now eight changed files
relative to offline fe11791/e933fc9: the previous seven plus
.github/workflows/publish-v46.yml. New exact-head validation/package/PR runs
supersede f9cbdee evidence; do not claim new source verified before they pass.
f9cbdee real llama.cpp CPU inference/bootstrap and memory/model deletion passed
on all five targets; four full/bootstrap package targets passed. Native Apple
Silicon and its final package remained queued when inspected. This is not a
successful final package result. The original workspace remains offline; no
subsequent local status/sync/backup update is claimed.
