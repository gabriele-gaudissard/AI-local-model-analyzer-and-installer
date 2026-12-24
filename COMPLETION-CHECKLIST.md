> Current publication update (24 December 2026): v4.6.1 is published at tag v4.6.1, source074e9c0e80ecd06411ee702b3bf9e8ca49b8fc29, after PR #6 and21 exact-main gates. All18 public assets and the corrected real Linux public-channel update acceptance passed independent verification. The original post-publication Actions job failed a test-fixture assertion and remains recorded as failed. See [v4.6.1 evidence](docs/V461-PUBLISHED-VERIFICATION.md). Historical statements below are dated evidence, not the current release status. New physical-USB model requirements and final Apple Silicon approval remain open.

# Persistent v4.6 completion checklist

Current publication status, 24 December 2026: stable **v4.6.0** is published for
Windows x64, Linux x64/ARM64 and macOS Intel at immutable source
`bc6f55563dfdde434fcc58a12fa6dd02bf034cc3`, tag `v4.6`.
All 18 published files were downloaded and verified after publication, together
with 17 checksums, 304 source Git blobs, 21 successful exact-main gates and the
preservation of seven older releases / 69 assets. See the
[published verification record](docs/V46-PUBLISHED-VERIFICATION.md).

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


## Historical development checklist and consolidation evidence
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

## Recovered-workspace hidden-layout continuation

The complete original workspace was accessed and privately archived before any
edits; local synthetic history is not treated as remote ancestry. Parent remote
checkpoint is c09690b; previous source is 1c57f749. No reset/clean/force push used.
All rows below require fresh evidence for the source commit containing them.

| Requirement | Implementation | Current verification | Release gate |
|---|---|---|---|
| Selected memory identity isolation | record schema 4 / controls schema 2; source exclusions separate from ID deletion; per-ID UI selection | Native Linux tests incl common provenance, legacy controls, restore/import | Fresh five-target CI |
| Hidden internal portable structure | `.local-ai`, Windows Hidden flag, visible platform launcher | Native Linux executable and relocation | Native Windows/macOS/package gates |
| Offline Restore Launcher | Independent executable, version/platform/hash manifest, verified payload, conflict refusal and explicit backup | Native Linux real executable, missing payload, foreign file, existing launcher | Exact packaged repair + actual interface opening |
| Legacy layout migration | Per-directory journal, critical-data snapshot, mutation/role/engine drain, launch fence, same-volume rename and resume | Linux preserved PC/foreign data and crash-after-rename recovery | Fresh Windows/macOS native tests |
| Model delete beside installed name | Per-row controls, explicit model/backend/origin/size confirmation, ownership check and cancellation | Go shared weights/projector, invalid registry, retry journal and stale-revision tests | Real runtime + browser/package tests |
| Coordinated portable rollback | App/data plus visible launcher/helper/layout snapshot, external replacement conflict protection | Real Linux native success/failed-health/interrupted rollback | Five-target native update test |
| Privacy/bootstrap/process/association recovered changes | Original dirty fixes retained, tested with current code | Linux Go/vet; fresh full native/runtime tests requested | Do not reuse historical 1c results |
| GPU / USB physical evidence | Automatic CPU fallback and physical-boundary documentation | No physical GPU/USB available here | Never claim unavailable hardware tested |
| Stable release | Existing stable v4.5 preserved | New candidate must pass all required checks | Not published at this checkpoint |

The follow-up source adds explicit per-identity chat deletion selection (including
deselectable exclusive records), HTTP-200 partial-error handling in Chat,
per-row browser deletion/cancellation/retry tests, actual deletion during managed
llama.cpp generation, finalization-interruption resume and missing dynamic UI
translations. Native Linux real generation cancellation/deletion and packaged
bootstrap flow passed locally. Fresh CI is required; f47 package bootstrap checks
failed in the test harness and are not represented as full-package acceptance.

## Remote-only screenshot follow-up after executor outage

Last local clean synthetic commit fe11791 maps to remote e933fc9. All recovered
application code was uploaded before the executor disconnected. This successor
contains a test/docs correction on GitHub only; it has not been applied to the
offline checkout. Keep private recovery data and inspect both histories first.

At e933fc9 all five native restore/migration/update gates and four extracted
full/bootstrap package targets passed; Apple Silicon final runtime/package gates
remained pending or canceled and are not passed. The push real browser gate passed,
but the PR real browser gate twice missed an intermediate integer percentage after
successful installation. The screenshot test now observes real partial byte counts
from before start and slows only the actual browser loopback stream. No UI, model
or runtime data is fabricated; missing progress and installation errors still fail.
New exact-source native/browser/runtime/package gates are required. No stable
publication or merge is claimed.

## Archival publication safety

The final complete workflow audit additionally found v3 asset overwrite/source
push and automatic screenshot source-commit paths. They are now manual read-only
artifact jobs, matching the v4 archive. New release-policy tests prevent archival
publication or source pushes and preserve v4.6 source/gate/hash/no-overwrite guards.
Current screenshots continue through mandatory validation, not the archival job.
These remote-only workflow/test/docs changes require fresh exact-head checks.

The final publication job explicitly grants actions:read for authenticated
screenshot artifact retrieval and gate queries, with contents:write for the new
release only. A policy regression checks the job-local permissions. This remote
workflow/test/docs correction needs new exact-head checks; application code,
data schemas and models are unchanged.

## Resumed workspace and notice integrity

Actual original workspace access was verified again; clean fe11791 and the complete
Git/working tree were privately archived with all 1,097 entries read back. Eight
known remote changes were blob-verified and locally committed as 2f9c8c1. The next
five notice-integrity changes passed their new Go/ZIP-fixture checks but were not
committed locally before transport failed. The remote successor preserves their
known patch; inspect local status before any later synchronization.

Exact original CRLF notices are restored from verified official b13170/b13636
contents. Non-text Git attributes preserve bytes; embedded/written notice hashes
and packaged SOURCE.json entries are now checked, including corrupted synthetic
ZIP rejection. This corrects an actual provenance/hash inconsistency. It changes
notices and validation, not model/data formats or runtime versions. Fresh exact-head
native/runtime/package gates are mandatory; older successes remain baselines.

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
[V46-APPLE-SILICON.md](docs/V46-APPLE-SILICON.md) for exact source/run/job/correlation IDs.
The supported free macos-15 ARM64 alternative now retains every test and adds native
architecture assertions. No application/runtime/data format changes are introduced.
Fresh successor and exact-main gates remain required; source 6e package success
is not reused as successor verification. Async current results belong in PR #1 and
the final release verification record, avoiding documentation-only source churn.

## Windows dependency closure correction after source 209d3b1

Inspecting 103 PE runtime files in the exact source-209d3b1 candidate found a release blocker that earlier Windows inference tests had masked: MSVCP140.dll, VCRUNTIME140.dll and VCRUNTIME140_1.dll were imported but absent. Hosted Windows runners already supply them. Earlier Windows CPU successes do not establish an independent portable runtime. The correction provisions twelve hash-pinned original Microsoft x64 DLLs app-locally, validates Microsoft signatures during native bootstrap, includes the DLLs in both CPU/Vulkan full-package variants, and tests actual loaded paths during full-package and bootstrap inference. The installer is never executed; CAB extraction stays inside application-controlled storage. Interrupted/corrupt deployment is repaired from a verified cached original; a complete bundle works without network or cache, while a missing uncached component fails explicitly. This correction requires fresh source and artifact gates; implementation alone is not marked verified.

The xcode-27 diagnostic is separate from application development, checks out source 209d3b1 and asserts native ARM64 before ordinary tests. It cannot replace native application, llama.cpp, Ollama or extracted-package acceptance gates. No paid runner or relaxed release gate is used.

## Resumed CRT consolidation

The original workspace was accessed again with exactly six pending correction files and backed up privately, including Git metadata; 1,217 archive entries were read back. Development remote was still 9d81de0; no synchronization overwrote local content. The new Windows diagnostic passed on 8ae2b5a (run 51399522064), including signatures, Unicode paths and interrupted/offline recovery. PowerShell module isolation and relative CAB arguments fix the observed failures without weakening verification. The ZIP dependency audit now runs while its archive remains open. Fresh full gates and actual packages on the consolidated successor are mandatory. Source-9d81de0 PR ARM64 native tests passed; the three push ARM64 runtime/native checks did not. No merge or stable release is claimed.

## Publication ordering follow-up after verified main42ef4fe

| Item | Exact evidence | Successor requirement |
|---|---|---|
| Consolidated application | Head6d6fa8c: all32 mandatory push/PR/package jobs; merged main42ef4fe: all25 required gates passed | Fresh exact-head/main gates after publication correction |
| Apple Silicon | Main native159026390746, llama159015412222, package159042200710, Ollama159048965214 passed on actual ARM64 runners | Keep native/runtime/package gates mandatory |
| Existing released installation | Actual published v4.5 Linux binary updater into42ef4fe preserved old config/profile/history/language/backend and executable backup | Repeat for final candidate; no model-weight claim from sentinel |
| Stable publication | Draft495406687 uploaded21 assets; downloaded bytes and20 advertised checksums passed, then absent pending tag failed assertion | Explicit non-overwriting tag creation after byte verification; retain exact tag/main checks |
| Regression coverage | Actual publisher shell with simulated draft/tag API reproduces old failure and verifies corrected order, existing-ref/release and corrupted-download refusal | Real publisher must complete on new exact-main SHA |
| Historical assets | Seven stable releases/69 assets preserved; old unpublished candidate retained separately | Independently download final stable assets and recheck historical metadata |

No v4.6 stable publication is claimed by this checkpoint. The source change is
limited to publication, its regression test and current verification documentation;
application functionality, runtime pins and data schemas are unchanged.


## Rilascio stabile per piattaforma e continuazione

La prima v4.6 stabile è limitata a Windows x64, Linux x64/ARM64 e macOS Intel, dopo verifiche native/runtime/package sullo SHA effettivo di main. Apple Silicon resta in sviluppo, con v4.5 pubblicata come Legacy. Il publisher usa un manifest di quattro piattaforme e non pubblica binari Apple Silicon. Le pipeline di sviluppo mantengono le prove ARM64, senza continue-on-error. La mancata acquisizione del runner non viene classificata come bug applicativo.

Il requisito aggiuntivo di aggiornamento automatico periodico, download e applicazione differita coordinata di Analyzer/Chat è aperto. Il sistema esistente esegue controlli e applicazione con conferma; non viene presentato come automazione completa. Le preferenze, il rollback e la protezione dei dati esistenti devono essere mantenuti nella continuazione. La pubblicazione iniziale non conclude l'incarico.
