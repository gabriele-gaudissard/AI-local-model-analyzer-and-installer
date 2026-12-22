# Completion checklist

Baseline: source 013e0d1; evidence 9c4cd1d. development/v4.6 and PR #1 reused.
Prior run 51164815102: Windows/Linux unit/runtime checks passed, macOS jobs
were CANCELLED, not passed. No repository AGENTS.md exists in the source tree.
Full completion specification: docs/specifications/v46-completion.md.

| Requirement | Implementation | Verification / source | Next action |
|---|---|---|---|
| Concurrent chat modifications | CAS tokens for both physical copies; stable operation IDs and idempotent retry; tombstones | New test pending CI | Verify stale write, delete resurrection, retries, generation |
| Portable app/data update rollback | Implemented candidate: schema manifest, drive-local snapshot, maintenance lease, trial startup and rollback | Native tests pending CI | Verify successful/failed restart and interrupted recovery |
| Interrupted model migration | Resumable verified copy, source fingerprints, explicit installation resume | New tests pending CI | Verify interruption, modified source and existing destination |
| Associated memory | Schema 2 optional explicit chat references; associated copy-before-delete; shared/autonomous preservation | New tests pending CI | Verify chat moves, exclusive deletion, shared references and retry |
| llama.cpp/Ollama | Integrated CPU and owned Standard broker | Baseline runtime tests; new tests must run final source | Complete model/GPU/multimodal capabilities |
| Localization | Partial | Baseline only | Translate full notice/errors in ten languages |
| Packaging/licenses | CI development artifacts only | Baseline only | Produce supported platform packages and manifests |
| Release | Not published; stable remains v4.5 | Current repository metadata | Only merge/publish after required acceptance checks |
| Physical GPU/USB/power-loss | Not performed | No hardware available in workspace | Record exact unverified categories; use fault injection where applicable |

No item is complete merely because it is documented. This checklist must be updated
after each verification group; never label the task finished before stable publication.

Update candidate cb545fd: native update/health-failure rollback passed on Windows and macOS (run 51182219093). Newer schema-2 association and resume changes still require a fresh CI run.

Backend completion group now has bounded GGUF metadata parsing, compatible template/context
inspection, shared-file deletion, verified model update provenance, projector attachment,
OpenAI image content, streaming timings and optional pinned Vulkan/Metal runtime variants.
These are implemented candidates, not claimed hardware validation. New source must pass
native/runtime tests. Physical GPU offload and multimodal model-pair tests remain open.

Localization group: portable risk notice is now supplied for all ten languages,
including exact Italian buttons. Native Windows portable controls display the
experimental label, explanation and risk-information action. Primary error summaries
are localized by actionable category; exact upstream/OS diagnostics remain available
as technical details. Additional menu/backend/association labels are catalogued.
Full rendering and remaining dynamic status strings still require verification.
