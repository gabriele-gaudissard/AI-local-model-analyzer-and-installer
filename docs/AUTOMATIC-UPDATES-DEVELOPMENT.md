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

## Successor v4.6.1 acceptance

Versioned release metadata now binds the application version, tag, notes, platform
scope and update/data protocols. The previous v4.6 tag and assets are immutable.
Actual publisher shell tests reject existing refs/releases and corrupt downloads;
these API fixtures are simulated publication, not evidence of a published v4.6.1.

The Linux native Chat restart test runs the real production minute timer after a
committed update and observes another scheduled check. Its elapsed interval is
prepared in the disposable scheduling record; no successful network result is
assumed. A readiness test race on source 3f089d26 (HTTP 503 while maintenance was
being released) is fixed by waiting for both commit and removal of the owned
maintenance marker. The ownership check also prevents stale recovery from clearing
a newer transaction's marker. New source-specific CI remains required.

Source 3f089d26 acquired ARM64 runner 1000002191: job 159512043367 passed native
Go/race/vet, paired update recovery, llama.cpp inference/bootstrap and isolated
Ollama inference. Package job 159513649124 was cancelled without a runner or
executed steps. This is progress, not approval of a stable ARM64 package.

### Initial upgrade and normal use

Versions published before this coordinator cannot acquire its behavior
retroactively. Close Analyzer and Chat; install/run the new Analyzer explicitly.
For a Standard installation, use Open Chat once to replace its older companion
through the existing installed-Chat flow. Keep the executable at its installation
path. Subsequent coordinated updates verify both known executables; ambiguous or
mixed-version files require explicit repair rather than a guessed replacement.
Portable installation updates preserve the visible launcher and internal repair
payload. A failed trial restores app/data before reopening the prior interface;
headless and CI helpers do not open windows.

The native Windows Updates menu exposes Check for updates and checked automatic
check/download preferences. Web Analyzer and Chat expose the same settings.
Check/download defaults are enabled, application occurs on a later safe launch
when both roles have closed. Users can defer that restart. Offline launches keep
working with existing models; metadata checks report a recoverable network error,
and a fully prepared verified update can activate without downloading again.

The ecaf47c Windows run found a test-fixture error: Windows correctly refuses to
unlink the held scheduling lock, so deleting its complete directory did not
simulate removable-media loss there. The successor removes the portable identity
marker during the probe and asserts that no identity or prepared state is recreated,
while preserving user data. This is a portable-availability simulation, not physical
USB removal. Native Windows acceptance additionally exercises an actual paired
update from a predecessor-version coordinator fixture, returns to the real native
Analyzer and waits for the production periodic timer. Internal --skip-update flags
skip startup activation, not policy-controlled periodic checks in a live interface.
