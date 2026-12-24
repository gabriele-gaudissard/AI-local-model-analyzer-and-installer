> Current publication update (24 December 2026): v4.6.1 is published at tag v4.6.1, source074e9c0e80ecd06411ee702b3bf9e8ca49b8fc29, after PR #6 and21 exact-main gates. All18 public assets and the corrected real Linux public-channel update acceptance passed independent verification. The original post-publication Actions job failed a test-fixture assertion and remains recorded as failed. See [v4.6.1 evidence](V461-PUBLISHED-VERIFICATION.md). Historical statements below are dated evidence, not the current release status. New physical-USB model requirements and final Apple Silicon approval remain open.

# v4.6 comprehensive implementation audit

The complete continuation specification is preserved in
[specifications/v46-completion.md](specifications/v46-completion.md). The earlier
v4.6/continuation audits remain historical evidence, superseded by this document
and the final release's source/run verification record.

Current publication status, 24 December 2026: stable **v4.6.0** is published for
Windows x64, Linux x64/ARM64 and macOS Intel at immutable source
`bc6f55563dfdde434fcc58a12fa6dd02bf034cc3`, tag `v4.6`.
All 18 published files were downloaded and verified after publication, together
with 17 checksums, 304 source Git blobs, 21 successful exact-main gates and the
preservation of seven older releases / 69 assets. See the
[published verification record](V46-PUBLISHED-VERIFICATION.md).

Apple Silicon v4.5 remains **Legacy**; the new ARM64 package remains **In development**.
Its source-3f089d26 native runtime/update gate passed on ARM64 runner1000002191,
but full-package approval remains open. Coordinated Analyzer/Chat automatic
updates continue toward v4.6.1 in [PR #6](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/pull/6).
They are not described as an already released feature. The main README is entirely
English; all interface translations are retained. The overall task remains incomplete.

The sections below retain dated source-specific development evidence. References
to unpublished candidates, draft PRs or v4.5 as the then-current stable are
historical, not the current publication state. They must not be used to attribute
old tests to a later source. New release tags and assets never replace the earlier
stable releases.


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
- Added memory schemas 1/2 read compatibility, schema-4 backed-up revision upgrades, deleted-source provenance, quarantine, recovery and durable forgetting controls.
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

The pinned Ollama v0.40.25 environment source was inspected during the final
privacy audit. It supports MLX disk-cache controls and request-body debug logging.
App-owned Standard/portable runtimes disable persistent KV disk cache, readline
history and request-body debug logging; portable paths additionally override host
CUDA/Mesa/XDG cache state. External host services are not reconfigured. This
separates optional app history from runtime caching and prevents host cache-path
environment overrides from redirecting owned portable GPU writes. Unit and fresh
native/runtime/package gates cover the change. Upstream environment reference:
https://github.com/ollama/ollama/blob/v0.40.25/envconfig/config.go .

The final audit additionally corrected native/browser Analyzer role duplication,
Windows helper-process ownership, bootstrap helper/cache isolation and removable
bootstrap identity checks. Native advanced tools hand off the same role lock to
the web Analyzer. Memory association now respects the explicit save destination;
ordinary history autosave does not move memory. Explicit chat destination changes
transfer exclusive records only, with separate host-memory authorization. Shared
or autonomous records are never implicitly copied. Corrupt ordinary records retain
a working repair interface and do not suppress unrelated healthy retrieval; corrupt
deletion controls fail closed. An ephemeral deletion index avoids repeated N×M drive
reads without persisting extra personal information. These changes have dedicated
regression tests and require fresh native/package gates.

## Hidden layout and deletion selection continuation

Recovered original workspace and all dirty files were backed up privately before
changes. The former blocking deletion bug is addressed by schema-4 records and
schema-2 controls: explicit erasure matches stable IDs only. Provenance exclusions
block reimport/recreation but cannot hide or delete independent, unselected stored
identities. Old controls have verified atomic migration and preserved backups.
Physical copies of each selectable identity are shown together. Regression tests
cover common sources, same text/different IDs, offline copies and recovery.

Portable packaging/install now uses `.local-ai` and a visible native launcher.
Independent Restore Launcher validates its payload and refuses unknown same-name
files. Legacy layout migration has snapshots, launch fencing and a resumable
journal; interrupted directory rename is tested. Coordinated update tests now
cover paired shell components as well as data/schema rollback. Per-model deletion
has individual confirmation, ownership restrictions, shared-file protection,
stale-revision checks and persistent partial-cleanup recovery.

Current Linux native tests exercise actual launcher repair/opening and relocation,
update success/failure/interruption, and migration/resumption. Physical USB and GPU
are unavailable. Fresh five-target native/bootstrap/runtime/package/browser checks
remain mandatory; no source-1c evidence is attributed to these changes.

The follow-up review fixed a Standard Windows interoperability bug: the native
Analyzer's role record identifies a window/PID rather than an HTTP inference
server. Chat now treats that installation/analysis-only peer accordingly instead
of rejecting every llama inference as an invalid session. The real Windows runtime
job now opens the native Analyzer alongside Chat and performs actual inference.
A browser assertion was also corrected to inspect the separate technical-error
field rather than expecting raw upstream diagnostics in the localized summary.

The final partial-operation regression exposed a second formatter issue:
`jsonOut` and streaming output overwrote explicitly supplied original diagnostics
with an already-localized summary. They now preserve the technical field while
localizing the public summary. A Go regression test and browser deletion-failure
and retry checks cover this. Integration fixture downloads have three bounded
transient retries and still verify expected SHA-256; failed fixture HTTP status
is now reported explicitly. These retries do not modify application downloads or
the blocked-network offline package test. Local Chrome could be downloaded but
its required Unix socket was denied by this executor; local browser checks are
not claimed passed. Hosted native browser gates remain mandatory.

Portable preparation now explains hidden-folder recovery in all ten consent
notices, before destination changes. Ollama deletion uses available digest revision
metadata and verifies the alias is absent before reporting success; a successful
HTTP response that leaves the alias installed is a partial error. Verified runtime,
model and update transfers now retry transient HTTP/transport interruptions at
most three times, preserve pinned partial content and honor cancellation; permanent
permission/integrity errors are not retried. The integration fixture is the same
public SmolLM2-135M architecture using Q4_0 instead of Q4_K_M after repeated upstream
HTTP 504 responses for that file. Both were verified against published file hashes;
this is a test-fixture change, not automatic modification of any user's model.

Native layout migration now has an actual executable end-to-end gate: a running
legacy app invokes its independent migration helper, the new hidden-layout app
becomes ready, portable memory/model sentinel/foreign files and independent PC
memory are checked unchanged, offline launcher validation succeeds and the new
role closes. It passes locally on Linux; its five native CI targets are separate
evidence. The guardian test retains five-second termination/socket-release
bounds, captures child errors and allows twenty seconds for initial process
readiness. Eight local race-enabled repetitions passed. This addresses an ARM
fixture-start failure without claiming it was a production leak or hiding it.
The real UI installer capture now reports the actual streamed failure body rather
than an uninformative missing-marker assertion.

## Final screenshot timing correction

Exact source e933fc9 passed all five native Go/static/race/restore/migration/update
jobs and four extracted full/bootstrap package targets. Its push browser job
passed, but the separate PR browser job twice failed to capture an intermediate
integer percentage after an otherwise successful installation. This is not treated
as a passing check. The initial download event can contain real bytes below 1%,
which the integer progress bar rounds to zero, and fast completion can occur
between browser frames.

The screenshot test now arms observation before starting installation, checks
genuine displayed byte counts (strictly greater than zero and less than the
file total), and uses a controlled slow browser loopback transport while reading
the actual application stream. It neither mocks downloads nor rewrites the UI
or progress events. Runtime/model transfers and inference remain real; installation
errors and missing progress still fail the test. The browser transport is restored
before chat/inference. Evidence text records this test condition.

The original executor disconnected after all source was saved. This follow-up
changes only the test and checkpoint/audit documents through a leased GitHub
fast-forward. It is not claimed to exist in the offline local checkout. Fresh
source/package gates are required again; no failed, queued or canceled Apple
Silicon check is counted passed.

## Archival workflow isolation before merge

The complete workflow review found two remaining historical hazards outside the
v4.6 publisher. publish-v3.yml could overwrite old v3 assets and push rebuilt files
to main; capture-screenshots.yml could commit generated README/images while the
exact-main release was being verified. The v4 archival publisher had already been
made read-only, but these two paths also needed isolation.

All three archival workflows now require manual dispatch, use contents:read and
save artifacts without publishing or pushing source. Existing release assets are
preserved. Current screenshots remain mandatory in validate-v46.yml and the stable
publisher still checks the exact main commit, successful source/package gates,
new tag/release exclusivity and downloaded asset bytes/hashes. Regression tests
reject archival write/publish triggers and missing stable publication guards.

This correction is remote-only while the original executor is offline. It changes
workflows, tests and audit/checkpoint documents, not application functionality.
Fresh checks must be associated with the successor commit.

The publication token audit also found missing explicit Actions read permission
for `gh run download` and the final gate/artifact record. The publish job now grants
`actions:read` alongside `contents:write`; upstream build/test and archival jobs
remain read-only. The policy test checks this permission in the publish job header.
Official endpoint requirements: https://docs.github.com/en/rest/actions/artifacts#download-an-artifact .
No runtime application permissions or host data paths change.

## Resumed executor and exact notice integrity

The original workspace was accessible again, at clean synthetic commit fe11791.
A fresh private archive outside the repository retained Git metadata and all
1,097 entries; every regular member was read back. Eight remote browser/workflow/
checkpoint files were reconciled only after validating their local e933 base and
the desired 8450434 Git blobs. Local synthetic commit 2f9c8c1 preserves that work;
no pull, reset, clean, force push or synthetic-history upload was used.

Tree comparison also distinguished 51 remote historical documents/images/downloads
absent from the synthetic checkout from actual application differences. Shared
application source matched. Two local upstream license files retained original
CRLF while their remote copies had been normalized to LF, inconsistent with the
b13170 SOURCE.json byte hash. Official b13170 source commit and b13636 contents
were fetched and confirmed identical to the original local bytes. Their exact
Git blob is 3ce22da38ff6f4c76047a72094eb431619df2b72.

Both original notices are restored. licenses/** is marked non-text for Git byte
preservation. A Go regression verifies pinned embedded and written notice hashes;
package audit verifies bundled SOURCE.json entries and a negative synthetic ZIP
test rejects newline-normalized content. The new Go check and positive/negative
ZIP fixture test passed locally before the next disconnect. These fixtures are
not real runtime/package tests. Runtime versions, user data and model weights do
not change.

The executor then disconnected while an unrelated cache inventory was attempted.
Five applied integrity-test/workflow files were not yet locally committed.
They are preserved through the known applied patch and reconstructed in the
remote successor with official original license blobs. Current documentation
edits are remote-only. Inspect actual local status when access returns; do not
assume it is clean or overwrite unknown edits. Fresh exact-source CI and actual
package acceptance remain mandatory before the authorized merge/publication.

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

## Actual final-candidate screenshot review

Candidate source 522d8a8 was downloaded and checked independently: artifact
17682214027 matched its published SHA-256, all 18 advertised file checksums and
the five update-manifest entries matched, and all 292 source-archive entries
matched exact remote Git blobs. Package privacy/notice audit checked 12 ZIPs and
126 pinned notices. Actual web/native Windows screenshots were downloaded with
their artifact hashes and inspected; they are test data, not private user data.

That visual review found a stale hardware-monitor prefix: it displayed
`Ollama: llama.cpp b13636` while the selected backend correctly showed llama.cpp.
The monitor now uses the existing ten-language Backend label. The actual browser
acceptance additionally checks the displayed active-engine line before taking its
runtime screenshot. This is a UI correction, not a backend/runtime/schema change.
The successor must pass fresh source/browser/runtime/package gates; 522d8a8 results
remain explicitly historical. Other screenshots confirmed unchecked optional
memory erasure, separate origins, model-copy confirmation and the native portable
experimental notice. No physical GPU/USB verification is inferred from images.

## Guardian test readiness publication race

On source 2697a999, PR run 51384469863 job 158762518305 passed ordinary tests,
native update/restore/migration and vet, then its race run failed guardian readiness
after 0.07 seconds. The helper used WriteFile, so the parent could see an empty
file between creation/truncation and the address write, break its polling loop and
incorrectly report a 20-second deadline. This is a test readiness-publication race,
not evidence that the production guardian leaked or that an actual timeout elapsed.

The test now accepts only a complete nonzero loopback address. Its real child
deliberately exposes empty and partial markers before publishing readiness, making
the previously intermittent condition deterministic. Existing 20-second startup
and five-second shutdown/socket-release bounds are unchanged. A private Go overlay
with the old polling condition reproduces the premature failure without editing
repository source; corrected race-enabled repetitions and fresh full native gates
verify the fix. No test is skipped, softened into success or removed.

## Windows dependency closure correction after source 209d3b1

Inspecting 103 PE runtime files in the exact source-209d3b1 candidate found a release blocker that earlier Windows inference tests had masked: MSVCP140.dll, VCRUNTIME140.dll and VCRUNTIME140_1.dll were imported but absent. Hosted Windows runners already supply them. Earlier Windows CPU successes do not establish an independent portable runtime. The correction provisions twelve hash-pinned original Microsoft x64 DLLs app-locally, validates Microsoft signatures during native bootstrap, includes the DLLs in both CPU/Vulkan full-package variants, and tests actual loaded paths during full-package and bootstrap inference. The installer is never executed; CAB extraction stays inside application-controlled storage. Interrupted/corrupt deployment is repaired from a verified cached original; a complete bundle works without network or cache, while a missing uncached component fails explicitly. This correction requires fresh source and artifact gates; implementation alone is not marked verified.

The xcode-27 diagnostic is separate from application development, checks out source 209d3b1 and asserts native ARM64 before ordinary tests. It cannot replace native application, llama.cpp, Ollama or extracted-package acceptance gates. No paid runner or relaxed release gate is used.

The first CRT correction head 9d81de0 correctly failed its new native acceptance gate. The original Microsoft package itself had a valid Microsoft Authenticode signature, but Windows PowerShell inherited PowerShell 7 module paths and could not load its Security module. Signature verification now explicitly selects the native Windows PowerShell system module path instead of bypassing signature checks. The existing runtime-signature helper uses the same environment isolation. The first package audit also exposed a closed-ZIP scope error in the newly added CRT checks; the checks now run inside the open archive context. A real previous Windows ZIP augmented with the original Microsoft payload passed hash auditing, and a damaged-DLL variant was rejected. This mixed-source audit fixture is not represented as final-package native validation. Fresh final-head native and package results remain required.

The isolated Windows diagnostic confirmed the original Microsoft package signature as Valid (Microsoft Corporation, Microsoft Code Signing PCA 2024). After system-module isolation, the Unicode-path fixture reached CAB extraction and exposed expand.exe failure with absolute non-ASCII arguments. Extraction now uses ASCII relative names within the Unicode staging working directory; the runtime installer is still never executed. The source-9d81de0 actual Standard and portable bootstrap inference job 158810017003 passed and inspected actual server modules: MSVCP140.dll, VCRUNTIME140.dll and VCRUNTIME140_1.dll loaded from the application runtime, and all twelve DLL digests matched. That does not waive the separate Unicode/recovery native acceptance failure or the failed package-audit gate; both are corrected and must pass on the final head.

The isolated corrected native Windows diagnostic passed at commit 8ae2b5a4388d0aea94dc7867af74ac0a0d505dde, run 51399522064/job 158814904619. It performed the real Microsoft download and Authenticode checks, Unicode CAB staging, interrupted/corrupt deployment recovery with application HTTP disabled, complete-runtime operation without a cache, explicit failure for a missing uncached component, and staging release. This test precedes consolidation and is not substituted for the full successor-head package/native gates.

After resumption, the previously queued source-9d81de0 PR native Apple Silicon job 158810046570 was actually successful on ARM64 runner 1000001865. Push native, dedicated llama.cpp and Ollama Apple Silicon jobs remained canceled without a runner. Capacity therefore was not assumed permanently unavailable; successor exact-source checks remain required.

## Verified main and publication ordering correction

Head6d6fa8c passed all32 mandatory branch/PR/package checks. Its normal merge42ef4fe
independently passed all25 main gates, including real ARM64 native/llama/Ollama and
extracted full/bootstrap CPU acceptance. Actual published v4.5 Linux updater
compatibility additionally passed with legacy config/profile/history/backend
preservation. Physical GPU/USB tests remain unavailable and are not inferred.

The publisher uploaded and downloaded21 new draft assets, verified20 checksums and
byte equality, then exposed an ordering defect: a draft does not yet have its new
tag. The successor creates refs/tags/v4.6 explicitly, only after byte verification
and a current-main assertion, using a POST that refuses an existing ref. Existing
release/tag guards and final exact-tag/main checks remain. An executable simulated
API regression runs the actual shell, reproduces the original failure and tests
correct publication, existing release/ref preservation and corrupt-download refusal.
It is not represented as a real GitHub publication test. The previous draft and
its assets are retained under a separate unpublished candidate name. Fresh exact
successor/main gates and published-asset checks are still required.


## Rilascio stabile per piattaforma e continuazione

La prima v4.6 stabile è limitata a Windows x64, Linux x64/ARM64 e macOS Intel, dopo verifiche native/runtime/package sullo SHA effettivo di main. Apple Silicon resta in sviluppo, con v4.5 pubblicata come Legacy. Il publisher usa un manifest di quattro piattaforme e non pubblica binari Apple Silicon. Le pipeline di sviluppo mantengono le prove ARM64, senza continue-on-error. La mancata acquisizione del runner non viene classificata come bug applicativo.

Il requisito aggiuntivo di aggiornamento automatico periodico, download e applicazione differita coordinata di Analyzer/Chat è aperto. Il sistema esistente esegue controlli e applicazione con conferma; non viene presentato come automazione completa. Le preferenze, il rollback e la protezione dei dati esistenti devono essere mantenuti nella continuazione. La pubblicazione iniziale non conclude l'incarico.
