# Development continuation checkpoint — 23 December 2026

Version 4.6.0 in development; branch development/v4.6; existing draft PR #1.
Stable v4.5 is preserved. No v4.6 merge, tag or stable publication is claimed here.
All earlier specifications remain applicable; see specifications/v46-completion.md,
V46-FINAL-AUDIT.md, COMPLETION-CHECKLIST.md and the PR's current exact-head results.

## Workspace and preservation

Environment 6aa68389958481918e8c56799f760904, workspace
/workspace/scratch/1ae15bdceef2, repository in repo/. It was recovered and later
disconnected repeatedly. Actual access was verified again at clean local synthetic
fe117919acacbf0a6e4779c824eef837e8f57509, mapped to remote e933fc9.
No AGENTS.md was found in the repository/ancestors; user project instructions apply.

Before reconciliation, a fresh private full archive outside the repository retained
Git metadata, staged/unstaged patches, inventory and all 1,097 entries. Every regular
member was read back. Earlier private archives remain. Never publish these backups,
credentials, user history/memory or model weights.

Eight remote files through 8450434 were reconciled after exact base/desired Git-blob
checks and committed locally as 2f9c8c1c265ec11feb51478af6406445e37b418a.
Synthetic history is deliberately preserved, not treated as remote ancestry.
A private REMOTE-MAPPING-resumed.json records that reconciliation.

The comparison found 51 remote historical files absent from the synthetic checkout,
and two licenses with original CRLF locally versus normalized remote LF. No local
user changes were discarded. No reset, clean, blind pull, checkout overwrite or
force push was used. Historical remote assets are retained by successor trees.

## Latest local changes and outage

Five known integrity changes were applied after local 2f9c8c1 and remain uncommitted
at the last successful access:

- .gitattributes
- runtime_notices_test.go
- scripts/audit-packages.py
- scripts/test-license-audit.py
- .github/workflows/package-v46.yml

The embedded/written notice Go regression passed. Synthetic ZIP fixtures accepted
original bytes and rejected a normalized license. These results were collected
successfully; the following read-only cache inventory lost transport. The selected
environment now reports offline. Do not claim a current clean status or commit of
these five files without reopening and inspecting it.

The remote successor reconstructs those known applied changes, restores two exact
official license blobs and updates notices/audit/checklist/checkpoint documents.
Document edits are not claimed present locally. Compare the local files with the
remote successor before reconciling; preserve any additional edits or untracked
files. The private backup predates the five integrity changes, so keep both the
patch/remote successor and the recovery archive.

## Consolidated functionality

- Managed pinned llama.cpp default for new compatible installs; Ollama retained.
- Isolated Standard/portable runtimes, owned-process guardians and CPU fallback.
- Experimental consent, destination preflight/direct selected-model download,
  selective resumable migration and preserved original installations.
- Visible native launcher with hidden .local-ai, Windows Hidden attribute,
  independent offline Restore Launcher and recoverable old-layout migration.
- Coordinated app/data/launcher/helper update snapshots and rollback/recovery.
- Hybrid independently stored local/portable memories with explicit host consent,
  UUID/revisions, unified retrieval/manager, conflict and backup/schema recovery.
- Schema-4 records/schema-2 forgetting controls: selected IDs alone authorize
  erasure. Common provenance/text cannot expand deletion to independent records.
- Chat memory checkbox unchecked by default; reviewable per-identity scope.
  Natural save/forget commands perform real storage mutations, never quoted or
  retrieved commands. Durable deletion controls suppress unintended resurrection.
- Per-chat independent PC/USB menu, apply-only changes, verified transfers,
  idempotency/CAS, partial-operation recovery and independent-memory preservation.
- Adjacent per-model deletion confirmation, exact copy/backend/revision, owned
  generation cancellation, shared-weight/projector protection and cleanup journal.
- Role/environment single instance, leases/reconnect, controlled final-tab/exit/
  safe-removal closure and no unrelated host-process termination.
- Ten-language UI, native Windows Analyzer, editor/IME/draft safeguards,
  hardware adaptations that preserve original preferences and existing features.

Optional encryption and automatic extraction are not implemented or claimed.
Lexical retrieval and same-identity conflict detection do not promise perfect
semantic understanding. Physical USB, power-loss, physical cross-computer transfer
and discrete GPU tests were unavailable.

## Latest correction: exact upstream license bytes

Both official source pins have identical original CRLF big-integer notices.
b13170 SOURCE.json records SHA-256
e9b0e94f628e00b5ed98046cfa041696ff89eebbbdd54108ee350625bc6d0363.
Their exact Git blob is 3ce22da38ff6f4c76047a72094eb431619df2b72.
Restore both original notices; do not rewrite their provenance hashes to hide
normalization. licenses/** -text prevents future checkout conversion. Go tests
check embedded/written notices, ZIP audit checks actual bundled manifests, and
synthetic negative fixtures are explicitly separate from real packages.

The complete workflow audit also removed historical v3 release replacement/source
push and automatic screenshot commits to main. Archival workflows are manual and
read-only. Publisher has contents:write and actions:read, with guards against
overwriting existing releases and checks of actual downloaded asset bytes.

## Verification boundary and next step

Local prior Go/vet/race, actual llama.cpp CPU stream/cancel/save/forget/model-delete,
actual launcher restore/open/Unicode move, legacy-process migration and paired
update success/failed-health/interrupted rollback passed during development.

f9cbdee real llama.cpp CPU and Ollama bootstrap passed on all five native targets;
four full/bootstrap package targets passed. Apple Silicon logs explicitly reported
GPU offload unavailable. On 8450434, Windows/Linux x64/Linux ARM64 and native Intel
checks passed; other macOS jobs were queued or canceled. These are historical
baselines, not verification of the notice-integrity successor. No failed/queued/
canceled check counts as successful final-source verification.

Continue with exact-head Go/static/race/native/runtime/bootstrap/browser/package
checks and inspect actual final artifacts/screenshots. Fix reproducible failures.
The current PR body records exact source/run IDs without triggering source changes
just to log asynchronous results. Then ready/merge the existing PR respecting
protections and execute the exact-main gated publication. Verify actual stable
assets, hashes/latest channel and unchanged previous releases. Stable publication
is already authorized. No additional confirmation is needed.

## Resumed acquisition diagnosis and source reconciliation

The original repository was accessed again and privately backed up, including Git
metadata; all 1,115 archive entries were checked and every regular file read back.
The five outstanding local files matched remote 6e114627 exactly by Git blob hash.
The four remote documentation updates were reconciled after inspection; local
synthetic commit 4aee506 preserves the consolidated state. All shared application
source/resources and original notice bytes match the remote source. The 51 remote
historical files absent from the synthetic checkout remain in successor remote trees.
No unknown changes were discarded and no reset/clean/blind pull/force push was used.

The four missing Apple Silicon checks were diagnosed from their actual GitHub
annotations, not just empty runner fields: hosted acquisition failed after multiple
attempts with internal-service errors and an ARM64 capacity notice. See
[V46-APPLE-SILICON.md](V46-APPLE-SILICON.md) for exact source/run/job/correlation IDs.
The supported free macos-15 ARM64 alternative now retains every test and adds native
architecture assertions. No application/runtime/data format changes are introduced.
Fresh successor and exact-main gates remain required; source 6e package success
is not reused as successor verification. Async current results belong in PR #1 and
the final release verification record, avoiding documentation-only source churn.
