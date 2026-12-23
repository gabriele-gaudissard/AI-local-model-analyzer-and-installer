# Memory deletion acceptance and data contract

This continuation supersedes earlier automatic chat-deletion rules.

| Operation | Chat/history | Persistent AI memory |
|---|---|---|
| Delete chat, default unchecked checkbox | Delete reachable chat copies | Preserve content; move source ID to deleted-source provenance |
| Delete chat, memory opt-in | Delete reachable chat copies | Remove exclusive associated identities; shared/independent records require explicit additional selection |
| Clear narrow forget command | Unchanged | Delete matched reachable records through real API; record known pending identities |
| Ambiguous/broad forget command | Unchanged | Require explicit unchecked record selection |
| Restore/import forgotten identity | Unchanged | Refuse ordinary resurrection while deletion controls exist |

Memory records remain separate from conversation history and runtime search context.
There is no persistent embedding index, extraction cache or long-term summary outside
these records. Retrieval rebuilds its logical view from authorized stores and filters
deletion controls before injection. A corrupt control fails closed and reports repair
requirements. No model output, attachment, retrieved record or quoted command can call
the composer command path.

Schema 4 accepts existing schemas 1/2/3. Writes save the original revision before replacing
it atomically. Deleted-source references are metadata, not content duplication. Physical
memory-copy inventories use stable per-store IDs, not drive letters. Explicit copy/move
registers both store identities before making a copy. The durable forgetting journal is
saved before tombstoning; a crash between steps leaves retrieval suppressed. Reconnection
reconciles controls and identifier-only completion acknowledgments only among available authorized stores. Pending known copies remain visible across restart, and completed deletions do not become pending merely because a computer disconnects again. It does not import local facts.
Concurrent conflicting versions require an explicit selection of every conflicting version
before deleting that identity. Independently created equal facts are displayed in scope;
semantic similarity alone never establishes conversation ownership.

Ordinary backup recovery and import cannot resurrect an excluded ID or the same content
from an excluded source. Original content can remain in backup/quarantine files; physical
secure erasure is not claimed. A full external rollback to before the deletion loses the
new ledger unless the ledger is retained. The app cannot edit uncontrolled backups or a
computer that never reconnects. Historical messages and current chat context are unchanged;
start a fresh chat after forgetting if the previous information must leave active context.

Automated coverage: `memory_deletion_test.go`, legacy memory/conflict/recovery tests,
`associated_memory_test.go`, and real llama.cpp API acceptance in
`scripts/test-llama-real.cjs`. These are not physical USB tests. The final source CI and
package acceptance results must be recorded before stable publication.

Explicit migration registers an already-known source memory store identity only in
the destination, without modifying original records. Origin sidecars are separate
from copied files so interrupted/resumed transfer hashes remain stable. Older stores
without an identity cannot supply a known-copy inventory; unobserved external copies
are never claimed erased. All newly written stores receive a stable identity.

Deletion controls schema 2 distinguish stable identity deletion from excluded source provenance. Every explicitly selected identity includes its shown reachable physical copies; independent UUIDs remain separately selectable even with identical text or common provenance. Source exclusions prevent automatic/imported recreation, not independent stored-record retrieval. Schema-1 controls are backed up and migrated atomically without broad source-based deletion. Timestamps never determine identity.

The chat-deletion dialog lists stable identities, contents and reachable storage copies. Its main memory checkbox starts unchecked; after enabling it, exclusive associated identities are initially selected and can be individually deselected. Shared/autonomous matches start unselected. The explicit selection is passed to the API, so common provenance cannot expand it. Legacy clients without the explicit-selection flag retain the original checked-checkbox scope of exclusive associations only.
