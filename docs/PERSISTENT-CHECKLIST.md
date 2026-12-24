> Current publication update (24 December 2026): v4.6.1 is published at tag v4.6.1, source074e9c0e80ecd06411ee702b3bf9e8ca49b8fc29, after PR #6 and21 exact-main gates. All18 public assets and the corrected real Linux public-channel update acceptance passed independent verification. The original post-publication Actions job failed a test-fixture assertion and remains recorded as failed. See [v4.6.1 evidence](V461-PUBLISHED-VERIFICATION.md). Historical statements below are dated evidence, not the current release status. New physical-USB model requirements and final Apple Silicon approval remain open.

# Persistent completion checklist — 24 December 2026

Earlier specifications, audits and checklists remain part of the task. This table
records current evidence without retroactively assigning old results to new code.

| Requirement | Implementation | Verified source | Status / next step |
| --- | --- | --- | --- |
| Preserve and recover workspace | Original repository and shared Git worktrees accessed; private readable backups retained; synthetic history mapped to remote trees | Original workspace, current Git states checked | Release and updater successors consolidated locally; private recovery copies verified before reconciliation |
| First stable release | Four approved platforms, explicit tag creation, non-overwriting publisher | bc6f555; run 51560637816 attempt 2 | Published and independently downloaded/verified; no tag movement permitted |
| Source, assets and licenses | 18 assets, 17 checksums, 304 source blobs, 108 pinned notices | bc6f555 | Verified; seven previous releases / 69 assets unchanged |
| Integrated runtimes, models and portability | Existing llama.cpp/Ollama, offline CPU packages, isolation and direct portable storage preserved | bc6f555; 21 exact-main gates | Native VM/CPU and actual package/bootstrap acceptance passed for Windows, Linux x64/ARM64 and Intel macOS |
| Hidden portable layout / Restore Launcher | Existing layout migration, native launcher and offline repair retained | bc6f555 native/package acceptance | Verified within stated VM/directory test scope; physical USB not available |
| Memory and chat data protection | Hybrid stores, selected-identity deletion, forgetting ledger, optional chat memory deletion, destination transfers retained | bc6f555 automated/native suites | Existing acceptance evidence retained; repeat affected tests for update changes |
| Sessions and owned processes | Role locks, heartbeats, reconnect timeout, cancellation and safe-removal shutdown | bc6f555 native/lifecycle/runtime gates | Passed within documented bounded browser timeout; no unrelated process termination claimed |
| Automatic startup/periodic updates | Shared default-enabled policy, scheduler, resumable verified download, cancellation and settings | 3f089d26 baseline; v4.6.1 successor | Source 3f native runtime checks passed on Windows/Linux ARM64/macOS Intel/Apple Silicon; Linux x64 hit a readiness assertion race. The successor fixes the wait/marker ownership and needs fresh native CI; not yet released |
| Coherent Standard / portable activation | Paired Standard journal/data rollback; cached portable restart and shell recovery | Local d2bdbe4; four-target baseline 5b1acdee | Linux normal Analyzer/Chat restart, peer deferral and Chat-metadata rollback passed. Manual path unified; repeat final-source checks and finish native UI / published-channel acceptance |
| Preserve deletion controls through updates | Snapshots, rollback validation, candidate blocking after failed startup | 5b1acdee integration scenarios | Verified forgetting controls in Linux tests and native CI; extend final acceptance to all requested data and failure cases |
| Apple Silicon | ARM64 binaries and architecture assertions preserved; Legacy v4.5 download verified | 3f089d26: native 159512043367; package 159513649124 | Native ARM64 Go/race/update/runtime/bootstrap passed on runner 1000002191. Package cancelled without runner/steps; full-package approval remains open; no stable v4.6 ARM64 asset |
| README entirely English | Platform availability, actual stable links, Legacy/development distinctions, examples and captions reviewed | This documentation change | Completed on main d457de15 through PR #5; interface translations and Italian guides retained |
| Documentation / audit | Published verification record, development audit and this checklist | Source-specific records | Keep updated with subsequent real checks; documents do not substitute for implementation |
| GPU / physical storage | Software paths and CPU fallback preserved | See exact runtime logs | Physical discrete GPU, USB transfer and power interruption unverified; never inferred from compilation |
| Final v4.6 completion | All earlier mandatory scope plus automatic updater and Apple Silicon | Not yet a completed release | Continue development; first stable publication does not complete the task |

The temporary Intel runner-alternative PR #4 was closed without merging once the
original main retry succeeded. Its tested branch remains available. No existing
release or release tag is replaced by documentation changes.

## v4.6.1 successor checkpoint

- Main remains d457de153f32f38388bf3bc1cf7ee8b90b9e2e51; released v4.6 stays
  bc6f55563dfdde434fcc58a12fa6dd02bf034cc3. PR #6 is the automatic-updater successor.
- The versioned publisher/configuration target a new v4.6.1 tag and never reuse
  v4.6. A future release must pass exact-main gates and independent asset checks.
- Local Go/race/vet and Windows cross-compilation passed for the successor.
  Actual native Windows menu interaction/screenshots and final-source CI are due.
- Native Linux paired update/rollback, interrupted recovery and real post-update
  timer checks use disposable installation data. They are distinct from an update
  downloaded through the published stable channel, which remains to be tested.
- The Windows settings test exercises the actual native menu and shared Chat API;
  web screenshots exercise real running interfaces. These tests are not claimed
  passed until their successor workflow executes them.
- Private recovery archive recovery-auto-release-ave2yun6 was read back (1,133
  regular files; SHA256 30c2a563b1830970c179487203a5ef6d555649761d3aeab87e76647863dfd6fb).
  No private backup or user data is included in the repository.
