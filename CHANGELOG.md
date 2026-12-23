# Changelog

## 4.6.0 — development, not yet published

- Added integrated llama.cpp and optional verified Vulkan/Metal runtime variants.
- Preserved Ollama and isolated app-owned Standard/Portable runtime coordination.
- Added revision-protected chat persistence, idempotent operations and delete tombstones.
- Added explicit conversation references for AI memories, with shared/autonomous protection.
- Added portable application/data snapshots, schema checks, health trials and rollback.
- Added recoverable installation/migration checkpoints and verified partial transfer resume.
- Localized portable notices and primary error summaries in ten languages; upstream
  technical diagnostics are retained separately.
- Retained v4.5 stable assets; archival workflows cannot overwrite that release.

See COMPLETION-CHECKLIST.md for implementation and verification status.

### Memory deletion continuation

- Chat deletion now preserves AI memory by default. An unchecked opt-in removes exclusive associations; shared/independent related records require explicit selection.
- Standalone local composer commands save and forget real memory records, with conservative intent parsing and clarification.
- Schema 3 preserves deleted-source provenance. Durable ID/fingerprint deletion controls prevent ordinary restore/import resurrection; known disconnected copies reconcile on authorized reconnection.
- CPU runtime is provisioned before optional acceleration, and cached official runtime archives can be reused during portable creation.
- Extended portable subprocess isolation to PowerShell hardware/signature helpers and all integrated runtime user/cache paths.
