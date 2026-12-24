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
| Automatic startup/periodic updates | Shared default-enabled policy, scheduler, resumable verified download, cancellation and settings | 5b1acdee baseline; local d2bdbe4 successor | Four native targets passed on baseline; successor Linux/race tests passed; fresh remote CI due, not yet released |
| Coherent Standard / portable activation | Paired Standard journal/data rollback; cached portable restart and shell recovery | Local d2bdbe4; four-target baseline 5b1acdee | Linux normal Analyzer/Chat restart, peer deferral and Chat-metadata rollback passed. Manual path unified; repeat final-source checks and finish native UI / published-channel acceptance |
| Preserve deletion controls through updates | Snapshots, rollback validation, candidate blocking after failed startup | 5b1acdee integration scenarios | Verified forgetting controls in Linux tests and native CI; extend final acceptance to all requested data and failure cases |
| Apple Silicon | ARM64 binaries and architecture assertions preserved; Legacy v4.5 download verified | 5b1acdee jobs 159368522256 / 159369684857 | Both cancelled without runner/steps; native runtime/full-bootstrap approval remains open; no stable v4.6 ARM64 asset |
| README entirely English | Platform availability, actual stable links, Legacy/development distinctions, examples and captions reviewed | This documentation change | Completed on main d457de15 through PR #5; interface translations and Italian guides retained |
| Documentation / audit | Published verification record, development audit and this checklist | Source-specific records | Keep updated with subsequent real checks; documents do not substitute for implementation |
| GPU / physical storage | Software paths and CPU fallback preserved | See exact runtime logs | Physical discrete GPU, USB transfer and power interruption unverified; never inferred from compilation |
| Final v4.6 completion | All earlier mandatory scope plus automatic updater and Apple Silicon | Not yet a completed release | Continue development; first stable publication does not complete the task |

The temporary Intel runner-alternative PR #4 was closed without merging once the
original main retry succeeded. Its tested branch remains available. No existing
release or release tag is replaced by documentation changes.
