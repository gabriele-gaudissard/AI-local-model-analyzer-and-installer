# Automatic-update continuation — 24 December 2026

This checkpoint supplements all earlier specifications, audits and checklists.

## Published and preserved

- Stable v4.6.0 is published at tag v4.6, source bc6f55563dfdde434fcc58a12fa6dd02bf034cc3.
- Release 495958648 has 18 independently downloaded/verified files, 17 advertised checksums, 304 source Git blobs and 21 successful exact-main gates. Seven previous releases / 69 original assets were unchanged.
- Main d457de153f32f38388bf3bc1cf7ee8b90b9e2e51 includes the entirely English README through PR #5. UI translations remain intact.
- PR #6 / development/automatic-updates contains the successor v4.6.1 coordinator. No v4.6.1 publication or merge is claimed here.

## Workspace and remote-only continuation

The original environment 6aa68389958481918e8c56799f760904 was accessed, backed up and used. The clean local updater worktree at automatic-updates/ reached local synthetic commit 8536460, mapping to remote 4d3b7bc40c580f91705c2416a266f2017173a88c. The histories must not be blindly equated or pushed over each other.

The environment subsequently became offline. A new private published-channel test command did not start because exec-server transport disconnected; its file and result are not claimed created. A separate public clone attempt had failed TLS certificate validation; validation was not disabled, and the original workspace was not overwritten.

This successor is a curated remote-only change on the existing PR branch. Its six test/workflow files and this checkpoint must be reconciled into the local worktree when it is actually accessible. Do not reset/clean/pull over it. Read Git state, back up, compare the remote tree, and preserve the 51 historical remote files absent from the synthetic checkout.

Private backups outside Git include recovery-auto-release-ave2yun6 (1,133 regular files read; SHA256 30c2a563b1830970c179487203a5ef6d555649761d3aeab87e76647863dfd6fb) and recovery-native-updater-fix-q7fxeyp2. Never commit backups, tokens, fixtures or user data.

## Source-specific evidence

- Source 3f089d26: Apple Silicon native Go/race/vet, paired updater, real llama.cpp/bootstrap and isolated Ollama CPU inference passed in job159512043367 on ARM64 runner1000002191. Its full-package job159513649124 was cancelled without runner/steps.
- Source ecaf47c: Windows exposed a test fixture that tried to unlink its held lock. It was corrected to simulate loss of the portable identity marker while preserving data. This run was manually cancelled after the known Windows failure to allow the successor; do not label that cancellation as an application pass or solely capacity failure.
- Source 7ce8f00: Windows/Linux x64/ARM64 native/runtime and four-platform package results must be read from run51613836108. Its native Windows PR UI test used an unavailable managed LegacyIAccessiblePattern type.
- Source 4d3b7bc: native Windows Go/race/rollback passed. Actual menu defaults, accessible interaction, shared Analyzer/Chat preference and screenshots passed. The added real native restart then read the process record before its window was visible. This successor waits for the actual window, retaining the GUI/periodic-worker/exit assertions.
- Local source mapped to7ce8f00: Go/race/vet and Windows cross-compilation passed; real Linux paired/portable helper success, failed-health rollback, metadata-failure rollback and interrupted recovery passed. Native updated Chat observed the real minute-timer check and controlled session release. Prepared metadata and model sentinels are synthetic, distinct from published-channel acceptance.
- All changed successor files need their own CI. Do not reuse the above results to claim the new source passed.

## Added published-channel gate

The publisher retains all21 pre-publication gates and immutable tag/source/byte checks. A separate read-only post-publication job downloads actual public assets again, checks every checksum, all source Git blobs and executable source metadata, then runs the real historical v4.6 helper into the new published executable and exercises the coordinator through production stable metadata/download URLs. The predecessor coordinator is explicitly built from released source with a4.6.0 version override; it is not misrepresented as the original v4.6 implementation.

The post-publication job is separately rerunnable if needed without rerunning the publisher or overwriting a release. It verifies paired replacement, live-peer deferral, explicit settings, synthetic data/backend preservation and controlled shutdown. Its script is not claimed passed until the job actually runs. Physical USB/GPU/power loss, signing/notarization and encryption at rest are not claimed.

## Next steps

1. Read fresh PR #6 and workflow results on the successor SHA; correct any actual failures.
2. Finish native Windows GUI restart/timer acceptance and all approved-platform runtime/package gates.
3. Preserve separate Apple Silicon native and full/bootstrap evidence; do not infer package approval from its native runtime result.
4. After mandatory checks, make PR #6 ready, merge normally, identify actual main SHA and let the versioned v4.6.1 publisher verify that source.
5. Check the separate real published-channel gate, downloaded assets, licenses, update selection and old-release preservation. Update English main README/guides/changelog/audit with actual publication, not promises.
6. Continue Apple Silicon approval and a subsequent immutable release when ready. First four-platform publication does not complete the task.

No TASK FINITA claim is justified by this checkpoint.

## Documentation-only publication paths

Root Markdown documentation edits are now excluded from push publication alongside README/docs, so a checklist or changelog wording correction does not try to reuse an immutable release tag. Code, workflow, release-config and schema changes still trigger the mandatory publisher. The root checklist now leads with the actual published four-platform source and preserves dated historical evidence. PR #7 separately corrects the main technical-audit introduction under docs/ without invoking the historical publisher.

## Confirmed hidden-window defect

Waiting25 seconds on af19d226 confirmed a live native process without a visible
window, beyond the initial timing hypothesis. configureUpdateProcess set
HideWindow=true for application GUI relaunches. This successor retains
CREATE_NO_WINDOW for consoles but removes that GUI hiding flag. Known historical
--skip-update/--update-restored relaunches also make a subsequent ShowWindow call
so the original helper's hidden STARTUPINFO cannot suppress the new interface.
The native test retains its visibility/periodic/exit assertions and additionally
exercises a real GUI with simulated legacy hidden startup flags. These changes
are not claimed verified until fresh CI passes.

Microsoft behavior reference:
https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-showwindow
