# Coordinated automatic updates — development evidence

This branch extends the existing interactive updater. It is not the source of the
first four-platform v4.6 stable release and must pass its own release checks.

| Requirement | Implementation | Evidence / remaining work |
| --- | --- | --- |
| Startup and periodic checks | Installation-scoped durable scheduler, immediate check then bounded periodic polling | Local Go tests, race detector; concurrent roles issue one probe |
| User choice | Shared schema-1 policy, default enabled checks/downloads; explicit disabled settings preserved with backup | Go/API tests; web controls translated in ten languages; native Windows menu cross-compiled, native interaction pending |
| Verified preparation | Stable platform-specific manifest, schema compatibility, checksum/size/provenance checks, resumable download | Real local executable with synthetic HTTP transport; not a published-channel update |
| Application lifetime | Worker context canceled and joined before interface shutdown releases storage | Cancellation tests; native lifecycle regression pending on CI |
| Portable restart | Checked cached bytes and metadata, no network during activation; existing app/data/launcher/Restore Launcher rollback engine | Actual native Linux helper, success, failed health rollback, interruption recovery; peer role prevents application |
| Standard restart | Both known Analyzer/Chat executables verified, frozen sessions and writers, data snapshot, replacement journal, token-protected startup trial | Actual native Linux paired success/failure and normal Analyzer/Chat restart; simulated interrupted replacement. Baseline 5b1acdee native helper/runtime tests passed on Windows/Linux/Intel; this successor needs fresh checks. |
| Data and privacy | Models excluded from snapshots; local/portable stores remain at their chosen destinations; deletion controls backed up and validated | Linux tests preserve preference/model sentinels and forgetting controls; physical USB/power-loss tests unavailable |
| Failed update | Candidate and verified backups retained; failed automatic candidate blocked from repeated activation | Local recovery scenarios; explicit manual retry shares the verified transaction without enabling automatic settings. Published-channel acceptance remains pending. |
| macOS runners | Development uses documented standard macOS 26 ARM64/Intel labels after macOS 15 jobs remained unassigned | Native process/Go/hardware architecture checks remain mandatory; no paid larger runner and no success inferred from queue/cancellation |

Prepared does not mean installed. Automatic installation happens on a subsequent
normal launch when the other role is closed. Explicit manual installation may
restart immediately when the peer is closed, after the caller exits safely. A live generation/download/transfer
in the peer role defers application. Disabling checks also disables automatic
activation; turning off downloads prevents new automatic downloads. The manual
“Check for updates” command uses the same Standard transaction engine. If the
other role is still open, it reports a prepared update and preserves that session.
A later explicit manual retry does not change disabled automatic preferences.

No persistent updater service is installed. While an interface is open, a single
installation performs a check at most once per configured interval (four hours
by default). Closing the application cancels downloads safely, retaining verified
resumable partial files in its own storage. Prepared portable activation works
offline. Initial download and metadata checks need Internet.

Interrupted replacement must recover the application and its data together.
Standard files introduced by a failed trial are retained in update-quarantine;
portable recovery uses the existing versioned snapshot engine. Backups and
quarantine are not secure erasure or encryption. Publisher signing/notarization
and physical GPU/USB tests are not claimed.

Open acceptance work: run the new workflow on the final feature SHA, exercise
native Windows settings and return to the native Analyzer, capture actual UI,
verify a real published-channel upgrade and install/restart from both roles,
complete all storage/network failure cases, update the versioned release workflow
for a subsequent immutable v4.6.x tag, and merge only after required checks pass.
The original v4.5 updater cannot retroactively gain these controls without an
initial explicit upgrade to a version that contains them.


Successor hardening: update journals reject nonregular/oversized files and unknown
phases; a Chat metadata failure restores both executables and data. Failed
candidates cannot be activated again until an explicit reverified retry, which
retains the previous failure record. Prepared indexes and scheduling are scoped
by OS/architecture so a moved drive does not lose another platform's staged
update. The shared policy, AI memories and conversations are not moved by this
change. Unreleased old cache paths are retained rather than deleting their files.

The manifest now advertises update protocol 1 and deletion-control schema 2.
The coordinator refuses an incompatible candidate before activation. Existing
legacy update-helper entry points remain available for the initial upgrade.
Internal health-trial flags no longer disable periodic checks for the entire
post-update session; checks resume after commit and use the persisted interval.
