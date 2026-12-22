# v4.6 development candidate — release gate

**Do not publish this branch as stable.** It is an incremental implementation against
v4.5 (main commit 19d2534025123d318e3d5695fec4750603a502bd). The previous release
and installed data are not changed by this branch. No physical removable media or
actual Ollama model has been used in this development environment.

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
| 7 | Existing hardware detection reused; portable free-space check exists, but hardware-specific profile adaptation and driver diagnostics incomplete. |
| 8 | Web lifecycle implementation and deterministic lease tests; browser process closure, long suspension, native Analyzer role coordination, update interactions and Standard-owned Ollama subprocess ownership still require integration validation. |
| 9–16 | Core hybrid store and explicit retrieval implemented; category-aware semantic conflicts, explicit conflict-resolution transaction, multiple profiles, backup restore UI, schema migration and stronger deduplication not complete. Prompt framing is a mitigation, not a guarantee of immunity to injection. No at-rest encryption. |
| 17–19 | Portable root paths and runtime environment overrides, loopback and token-protected app API. Host trace behavior, child-process containment, runtime broker shutdown/release, filesystem disconnection, safe-removal UI exists but release of all removable-volume handles and OS-level ejection remain unverified/incomplete. |
| 20 | Primary new memory/portable labels localized; all error messages and controls require complete translation audit. |
| 21 | Cross-compilation only until validated; automatic official archive bootstrap Windows x64 only. Native Linux/macOS runtime compatibility not asserted. |
| 22 | Portable automatic updates disabled deliberately until verified update/rollback implementation exists. Standard update mechanism retained. |
| 23–24 | Existing tests retained and new unit tests authored; full native test and regression results must come from CI. |
| 25–27 | No real Ollama, physical USB, native GPU, actual screenshots or stable release assets verified yet. |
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
