> Historical audit: superseded by [the current comprehensive audit](docs/V46-FINAL-AUDIT.md). Its old missing-feature/status statements are not the current release claim.

# v4.6 development candidate — release gate

**Do not publish this branch as stable.** It is an incremental implementation against
v4.5 (main commit 19d2534025123d318e3d5695fec4750603a502bd). The previous release
and installed data are not changed by this branch. No physical removable media has been used. Real Ollama testing is performed on a GitHub-hosted CI runner; this does not establish physical-device compatibility.

## Implemented code paths

- Relative portable launcher discovery with a persistent random installation identifier.
- Windows x64 bootstrap from an official, version-pinned Ollama ZIP with published
  SHA-256. Full archive verification, bounded extraction with traversal and symlink
  rejection, destination write/space checks, and no marker until installation completes.
  Bootstrap is a separate step: launch the resulting Analyzer to install a selected model.
- Portable runtime process starts from the platform-specific executable, with a separate
  loopback port, stripped inherited Ollama overrides, redirected home/model/cache/temp
  environment variables, and a per-installation authenticated broker with app leases.
  No host Ollama fallback in portable requests.
- Authenticated web heartbeats, independent per-tab lease IDs, role-specific OS locks,
  duplicate-launch reattachment, 15-second final-tab grace and 3-minute silent lease.
  Startup without a heartbeat expires after 2 minutes. Browser suspension beyond the
  lease can still close a session. Web Analyzer and Chat are independent roles.
- Explicit memory creation/edit/delete, storage origin, revision identifiers, fingerprints,
  tombstones, verified copy/move, backup before mutation, OS file locks, corruption
  reporting, opt-in retrieval with bounded keyword relevance. The host memory store is
  disabled by default on a portable session; its consent is session-specific.
- Existing history remains independent from memory. A separate destination selector and local-history consent exist. Default portable history location is
  beneath portable data; Standard history paths are unchanged.
- New draft workflow tests Go on Linux, Windows and macOS and cross-compiles five targets.
  Artifacts are development binaries, not a release.

## Requirements still blocking stable release

| Specification | Status / verification gap |
|---|---|
| 1–3, 5–6 | Bootstrap code exists, no native/runtime validation; only Windows x64 bootstrap. No bundled release package; selected model workflow is two-step; licenses/signature validation and runtime repair incomplete. |
| 4 | Explicit category-selective migration, manifest selection at API level, shared-blob deduplication and digest validation implemented; full UI per-model selector and interrupted-transfer resumption not complete. |
| 7 | Existing hardware detection reused; portable free-space check, temporary thread/context limits and oversized-model warning implemented. Full vendor-specific driver/VRAM adaptation remains incomplete. |
| 8 | Web lifecycle implementation and deterministic lease tests; browser process closure, long suspension, native Analyzer role coordination, update interactions and Standard-owned Ollama subprocess ownership still require integration validation. |
| 9–16 | Core hybrid store and explicit retrieval implemented; category-aware semantic conflicts, explicit conflict-resolution transaction, multiple profiles, backup restore UI, schema migration and stronger deduplication not complete. Prompt framing is a mitigation, not a guarantee of immunity to injection. No at-rest encryption. |
| 17–19 | Portable root paths and runtime environment overrides, loopback and token-protected app API. Host trace behavior, child-process containment, runtime broker shutdown/release, filesystem disconnection, safe-removal UI exists but release of all removable-volume handles and OS-level ejection remain unverified/incomplete. |
| 20 | Primary new memory/portable labels localized; all error messages and controls require complete translation audit. |
| 21 | Cross-compilation only until validated; automatic official archive bootstrap Windows x64 only. Native Linux runtime smoke passed with manual staging; automatic Linux/macOS bootstrap and native macOS runtime compatibility not asserted. |
| 22 | Portable automatic updates disabled deliberately until verified update/rollback implementation exists. Standard update mechanism retained. |
| 23–24 | Existing tests retained and new unit tests authored; full native test and regression results must come from CI. |
| 25–27 | Real Linux Ollama CI smoke succeeded on the third commit, using verified manually staged official runtime. Synthetic UI screenshot artifact available. Physical USB, native GPU, full screenshot list and stable release assets remain unverified; Windows bootstrap passed on a later CI run. |
| 28–30 | This is an initial implementation audit, not a completed full acceptance audit. Full end-to-end A→B→A, safe removal, process ownership and all previous behavior must pass before publishing. |

## Storage and privacy notes

Memory files are plaintext JSON. Local memory remains in the current user's per-user
application data. Portable memory remains under the portable root. No automatic transfer
between stores; copying or moving is explicit. Deleting a physical copy leaves other
copies intact. Backups stay within their corresponding store. Corrupt records are reported,
not silently replaced. The OS, browser and GPU driver can independently write logs and
cache. Ollama's loopback interface is not a security boundary against other local processes.

The initial Windows runtime archive pin is from the official Ollama release API:
https://github.com/ollama/ollama/releases/tag/v0.40.25
Runtime ZIP SHA-256: 200af8fb0c11526e1f35fff6302edd18908e571da77d30a228eeed49a73b0ec1.
This verifies integrity against the published asset digest, not a publisher signature.

First CI run failed to compile due to a function type mismatch between the streaming callback and portable installer. Fixed in the subsequent commit. A successful new CI run is still required.

Second CI attempt: Linux native tests and five-target cross-build completed successfully. Windows test TestModelMigration failed due to path normalization; corrected by comparing resolved root-relative paths, with Windows case-insensitivity. Native macOS job was still queued. Re-run required for current commit.

## Recorded CI evidence

- Commit 38554a2bd195cad6e20f035e22520d0e768a70ab, push run 51158140656: Linux native tests (including simulated A→B→A hybrid-memory tests), simulated lifecycle and previously existing mocked browser regression suite passed. Five-target cross-build passed. Real Linux Ollama job passed: correct isolated endpoint, shared runtime, model pull, generation, controlled shutdown and relocation. Windows Go unit tests including migration passed, but the job failed on the existing Win32 unsafe.Pointer vet diagnostic. macOS native job remained queued at inspection.
- A subsequent change removes the pointer conversion with a native memory-copy call. That change must be tested, and the final commit must pass the fresh CI matrix.
- Linux runtime tested with manually staged official archive; it is not proof of Linux bootstrap or physical-device support. The Windows bootstrap smoke test was subsequently executed successfully, as recorded below.

## Final observed CI status, 22 December 2026

Tested source commit: `d0df6231ed33661726a5f93863d76aebc0697088`.
[GitHub Actions push run 51158911968](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/actions/runs/51158911968).

| Job | Observed outcome |
|---|---|
| Linux native | 39 Go tests passed, go vet and build passed; lifecycle simulation and existing mocked browser regression suite passed. |
| Windows native | 39 Go tests passed, go vet and build passed. |
| Real Linux Ollama | Passed: official Linux archive SHA-256 verified, isolated/shared runtime, model pull, generation, controlled shutdown and relocation. Manually staged runtime, not Linux installer verification. |
| Real Windows portable bootstrap | Passed: official pinned archive installation through the application's portable bootstrap API, actual model pull, CPU generation, controlled shutdown. Directory-based CI test; not a physical USB test. |
| Cross-build | All five OS/architecture targets compiled. |
| macOS native | Queued at final inspection; not verified. |

Development artifact: `v46-development-cross-builds`, artifact ID `17590865340`, contains cross-built binaries and SHA-256 manifest. Screenshot artifact `v46-mocked-ui-screenshots`, ID `17590650222`, contains actual application UI with synthetic Ollama responses, not evidence of physical portability. Both are CI artifacts, not published stable assets.

The repository's main branch remains at `19d2534025123d318e3d5695fec4750603a502bd`; latest stable release remains v4.5. No v4.6 stable tag or release was published. No physical removable media or GPU backend was verified. The release gate remains open for all incomplete or unverified requirements above.
