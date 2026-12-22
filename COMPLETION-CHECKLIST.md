# Completion checklist

Baseline: source 013e0d1; evidence 9c4cd1d. development/v4.6 and PR #1 reused.
Prior run 51164815102: Windows/Linux unit/runtime checks passed, macOS jobs
were CANCELLED, not passed. No repository AGENTS.md exists in the source tree.
Full completion specification: docs/specifications/v46-completion.md.

| Requirement | Implementation | Verification / source | Next action |
|---|---|---|---|
| Concurrent chat modifications | CAS tokens for both physical copies; stable operation IDs and idempotent retry; tombstones | New test pending CI | Verify stale write, delete resurrection, retries, generation |
| Portable app/data update rollback | Implemented candidate: schema manifest, drive-local snapshot, maintenance lease, trial startup and rollback | Native tests pending CI | Verify successful/failed restart and interrupted recovery |
| Interrupted model migration | Existing verified copy; no resume yet | Baseline only | Persist file identities and partial checkpoints |
| Associated memory | Separate independent store exists | Baseline only | Explicit chat reference metadata and transactional destinations |
| llama.cpp/Ollama | Integrated CPU and owned Standard broker | Baseline runtime tests; new tests must run final source | Complete model/GPU/multimodal capabilities |
| Localization | Partial | Baseline only | Translate full notice/errors in ten languages |
| Packaging/licenses | CI development artifacts only | Baseline only | Produce supported platform packages and manifests |
| Release | Not published; stable remains v4.5 | Current repository metadata | Only merge/publish after required acceptance checks |
| Physical GPU/USB/power-loss | Not performed | No hardware available in workspace | Record exact unverified categories; use fault injection where applicable |

No item is complete merely because it is documented. This checklist must be updated
after each verification group; never label the task finished before stable publication.
