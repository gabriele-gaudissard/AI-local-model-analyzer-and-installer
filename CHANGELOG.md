# Changelog

## 4.6.1 — coordinated automatic updates (published 24 December 2026)

- One installation-scoped updater checks at startup and periodically, prepares verified stable downloads and applies them on a safe restart for Analyzer and Chat together. New installations enable checks/downloads; explicit preferences are preserved.
- Standard and portable activation use owned process coordination, version/schema checks, application/data snapshots, health trials and recoverable rollback. Portable launcher and Restore Launcher remain a coherent set.
- The Windows Updates menu and web settings share the same policy. Background workers terminate with the interface; no permanent updater service is installed.
- Prepared caches and scheduling are scoped to OS/architecture. Unapproved Apple Silicon assets cannot be selected as stable updates.
- Update ownership markers reject stale cleanup; post-update periodic checks resume only after the committed trial releases maintenance.
- Versioned release metadata produces a new immutable v4.6.1 tag; v4.6 and previous releases/assets are retained. All 21 exact-main pre-publication gates passed. Independent public-asset and real Linux published-channel upgrade acceptance passed; see docs/V461-PUBLISHED-VERIFICATION.md.
- Existing v4.5/v4.6 installations need an initial explicit upgrade to receive this coordinator. In Standard mode, close both applications, run the new Analyzer and open Chat once to refresh its installed companion. Models and data do not need to be downloaded again.

## 4.6.0

- Separate approved four-platform stable gates/assets from Apple Silicon development; retain v4.5 ARM64 Legacy.
- Treat a release without a compatible update asset as unavailable, without choosing another architecture.
- Periodic coordinated automatic download/application for Analyzer and Chat remains an explicit follow-up requirement.

- Added integrated llama.cpp and optional verified Vulkan/Metal runtime variants.
- Preserved Ollama and isolated app-owned Standard/Portable runtime coordination.
- Added revision-protected chat persistence, idempotent operations and delete tombstones.
- Added explicit conversation references for AI memories, with shared/autonomous protection.
- Added portable application/data snapshots, schema checks, health trials and rollback.
- Added recoverable installation/migration checkpoints and verified partial transfer resume.
- Localized portable notices and primary error summaries in ten languages; upstream
  technical diagnostics are retained separately.
- Retained v4.5 stable assets; archival workflows cannot overwrite that release.
- Create the new release tag explicitly after uploaded-byte verification; preserve
  draft assets and refuse existing releases/refs before stable publication.

See COMPLETION-CHECKLIST.md for implementation and verification status.

### Memory deletion continuation

- Chat deletion now preserves AI memory by default. An unchecked opt-in removes exclusive associations; shared/independent related records require explicit selection.
- Standalone local composer commands save and forget real memory records, with conservative intent parsing and clarification.
- Schema 3 preserves deleted-source provenance. Durable ID/fingerprint deletion controls prevent ordinary restore/import resurrection; known disconnected copies reconcile on authorized reconnection.
- CPU runtime is provisioned before optional acceleration, and cached official runtime archives can be reused during portable creation.
- Extended portable subprocess isolation to PowerShell hardware/signature helpers and all integrated runtime user/cache paths.

### v4.6 continuation: portable recovery and scoped erasure

- Hidden portable internals, visible native launcher, independent offline Restore Launcher and recoverable legacy layout migration.
- Per-installed-model deletion with exact-copy confirmation, owned generation cancellation, shared weights/projector protection and cleanup retry.
- Stable-ID-only memory erasure, separate provenance exclusion, schema-4 records/schema-2 control migration and per-identity physical-copy selection.
- Paired application/data/launcher/helper update rollback, bootstrap privacy and recovered process/association fixes.
- Fresh native/package/runtime acceptance required before stable publication.

Windows runtime verification now includes app-local Microsoft CRT dependencies, nonexecuting official-package bootstrap and cached offline repair. Actual inference gates inspect loaded module paths so preinstalled CI software cannot mask missing portable dependencies.
