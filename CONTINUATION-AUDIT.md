> Historical audit: superseded by [the current comprehensive audit](docs/V46-FINAL-AUDIT.md). Its old missing-feature/status statements are not the current release claim.

# v4.6 continuation: implementation and remaining release gate

This audit supplements V46-AUDIT.md. Main stable remains v4.5; version has not
been reduced. Existing PR #1 and development/v4.6 were reused. No repository
AGENTS.md was present in the recursive source tree. User-supplied AGENTS guidance
was applied. The prior full specification was available in the conversation.

## Added in this continuation

- Integrated llama.cpp backend, pinned to official release b13636 and per-asset
  SHA-256. CPU distributions for Windows x64, Linux x64/ARM64 and macOS ARM64.
  Automatic download, resumable verified archives, extraction, readiness, local
  API key, loopback listener, managed process containment, SSE chat conversion.
  Existing config keeps Ollama; new compatible installs select llama.cpp.
- Independent backend choice does not rewrite existing profiles, memories or history.
  GGUF import is a verified copy; original Ollama models are never silently reused.
  Candidate download selects a unique quantization and commit-pinned HF file with
  LFS SHA-256. Split and multimodal GGUF require more work; unsupported cases fail.
- Conversation destinations moved into the open-chat three-dot menu. Writes precede
  deletion, retained destination is re-read and verified, stable conversation IDs,
  pending state journals without message text, per-physical-copy tombstones.
  Independent AI memories are never deleted or moved by history operations.
  Per-store backups may retain prior content and are explicitly outside deletion.
- Session-only and chat deletion confirmation dialogs; Escape cancels. Local host
  persistence in Portable Mode requires explicit consent. Unavailable USB never
  redirects to the PC.
- Enter sends, Shift+Enter inserts a newline; IME composition is ignored; failed
  generation retains editor text and attachments, removes incomplete transcript turns.
- Portable experimental notice in the existing web installer, operation-specific
  acceptance gate before destination preparation. Italian full notice is present.
- Memory backup recovery can quarantine a corrupt current record and restore a
  previous valid revision with a new revision ID, under an OS file lock.
- Integrated portable bootstrap can provision the same pinned runtime automatically
  on supported platforms, independently of Ollama. Additional real CI jobs exercise it.
- Official llama.cpp license is embedded and copied with source/integrity notices.

## Important implementation limits: NOT stable-release ready

| Requirement group | Remaining work |
|---|---|
| llama.cpp | CPU inference must be validated on final commit. GPU selection/fallback, per-model architecture/template inspection, multimodal projectors, full model update/delete behavior remain incomplete. |
| Backend ownership | llama.cpp process ownership implemented; Standard Ollama ownership/broker was subsequently implemented and tested on Linux; additional crash/native-window acceptance checks remain open. |
| Portable | Integrated bootstrap implemented for official distributions above; macOS Intel has no pinned compatible archive in this release. Native/physical validation must be reported separately. |
| Updates | Portable automatic update/rollback with data-schema compatibility remains disabled and incomplete. No stable release may be made yet. |
| Schema/recovery | Existing schema 1 remains; no destructive migration introduced. Full interrupted-operation recovery UI and explicit semantic memory conflict transaction still incomplete. Conversation pending writes are retryable, but no unattended recovery deletes content. |
| UI/localization | Core menu labels translated in ten locales. Full risk notice and all new messages/errors still need all ten translations. Native checkbox risk label has not been fully updated. |
| Packaging | Existing CI outputs development binaries; complete Standard/Portable release packages and all bundled third-party notices still need review. |
| Hardware | No real GPU or physical USB transfer was performed. macOS/ARM native tests depend on available runners. |
| Acceptance | Full browser matrix (IME/mobile/popup/small screen/partial I/O failures) and full update migration/rollback acceptance tests are not complete. |

Code and documentation do not establish validation. CI outcomes from older commits
are recorded only as historical evidence. The final tested source commit and run
must be cited separately. No stable tag/release should be published while these
blocking requirements remain.

## Privacy and deletion

Memory and chat JSON are plaintext. A conversation transfer journal contains IDs,
fingerprints, requested/applied locations and error status, not message content.
Copies on other, disconnected computers and backups are not globally erased.
Deletion of an independent memory store is not inferred from conversation text.

## Offline use

Prepared llama.cpp runtime and imported/downloaded GGUF support local offline
inference. Initial runtime/model preparation, catalog discovery, metadata verification,
updates and repair downloads require Internet. Application startup does not
automatically download a replacement for an existing Ollama model.

Further source changes extend the Ollama broker to app-started Standard runtimes:
a responding external localhost:11434 service is never adopted or killed; otherwise
an application-owned dynamic endpoint is shared using authenticated leases. This
change requires fresh ownership/lifecycle testing on its source commit.

Explicit memory conflict resolution was subsequently added: the user chooses the
source version and authorizes replacing the other available store's version. Both
source and target revisions are checked; the target's previous version is backed up.
No automatic local-to-portable transfer occurs. A unit test exercises stale target
rejection. This replaces the earlier open item for a basic explicit conflict transaction;
semantic contradiction detection and multi-record transactions remain limited.

## Final observed verification for this continuation

Tested source: `013e0d17bbe28a857c9c96bd165e16497c7e59dc`.
Run: https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/actions/runs/51164815102

| Check | Observed result |
|---|---|
| Go tests, Windows x64 | 43 passed; go vet and build passed |
| Go tests, Linux x64 | 43 passed; go vet and build passed |
| Existing browser suite plus new editor/popup cancellation/deletion cancellation assertions | Passed with synthetic Ollama responses |
| Simulated lifecycle | Passed: duplicate launch, independent roles/tabs, simulated refresh, process shutdown and port release |
| Real llama.cpp CPU, Windows x64 | Passed: official verified bootstrap, GGUF import, actual inference |
| Real llama.cpp CPU, Linux x64 | Passed: official verified bootstrap, GGUF import, actual inference |
| Integrated portable bootstrap API, Windows/Linux x64 | Passed using directories on CI runners, not physical removable media |
| Real portable Ollama, Linux x64 | Passed: actual model pull/inference, shared engine, shutdown, directory relocation |
| Real Standard owned Ollama, Linux x64 | Passed: shared dynamic endpoint, first role exit preserves engine, final role exit stops engine |
| Real Windows portable Ollama bootstrap | Passed on this source commit |
| Cross compilation | All five targets passed |
| Native macOS tests and real llama.cpp macOS test | Queued at final observation; older commits' successes are not attributed to this source |
| GPU inference, physical USB A→B→A, mobile UI, forced power loss | Not performed |
| Portable app update/rollback and schema rollback | Not implemented, not tested |

CI artifacts on this run:
- `v46-development-cross-builds`, artifact 17593420787, includes five binaries and checksums. ZIP digest SHA-256 `df69e3b6a9470d522b20ead7f567faf81de7dafc78ed096a429a7fc351db1fe7`.
- `v46-mocked-ui-screenshots`, artifact 17591986832, actual UI with synthetic model responses. These screenshots do not prove GPU/physical USB functionality.

### Final release decision

Not eligible for stable publication. Portable update/data-compatible rollback is
absent; full notice/error translations, complete integrated model/GPU capabilities,
per-model packaging/licensing review, concurrent conversation-revision protection,
full migration-resume acceptance tests and remaining release checks are incomplete.
This is incomplete implementation work, not merely unavailable hardware verification.
No stable release/tag was created or merged. Existing stable v4.5 remains intact.

The docs-only evidence commit following the tested source uses [skip ci] and does
not change application source. No claim is made that the entire latest branch has
passed every release criterion.
