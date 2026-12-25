# Published v4.6.1 verification — 24 December 2026

- Stable release: https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/tag/v4.6.1
- Actual released/main source: `074e9c0e80ecd06411ee702b3bf9e8ca49b8fc29`; Git tree `134f9c8eb71c0f7af56f3a3e55969e29c1309daf`.
- PR #6 merged normally. Publisher run51656108666 completed all21 pre-publication gates and publish job159675957769. All18 actual public assets were independently downloaded and matched API sizes/digests and17 advertised checksums. Standard binaries identify the released source and a clean build.
- All337 exported source blobs match the actual remote Git tree. The3 omitted files are historical downloadable binaries/checksums under downloads/, deliberately excluded by scripts/package-v46.py. No application source blob is missing.

## Post-publication test correction and real result

The original separate post-publication job159676386632 failed its source-file-set assertion before running upgrade scenarios. It required historical downloads/ even though packaging excludes them. Subsequent local execution exposed two more test-fixture assumptions: raw downloaded candidates need an executable bit on Unix, and AvailableVersion contains the release tag prefix v. These corrections preserve every exported blob/checksum and live update assertion. They do not change released application bytes, move tags, replace assets or turn the failed Actions job into a pass.

The corrected acceptance script ran natively on Linux x64 against the immutable published source and public GitHub channel. A local Git inventory replica had the exact released tree; its synthetic commit ID was not presented as the remote commit ID. Results are in V461-PUBLISHED-VERIFICATION.json.

1. The actual original published v4.6 updater installed the actual published v4.6.1 executable. The live Chat API reported4.6.1, the old executable backup matched its previous hash, fixture data was preserved and controlled shutdown completed.
2. A predecessor fixture built from the released coordinator source with an explicit4.6.0 version override downloaded the actual stable application through production metadata/checksum/manifest URLs. This is a synthetic predecessor, not the historical v4.6 implementation.
3. Analyzer and Chat shared one prepared candidate. A live peer deferred replacement. After both roles closed, a normal restart replaced both known executables together, committed the health-checked transaction and removed maintenance markers. Explicitly disabled automatic checks remained disabled.
4. Synthetic configuration, profile, history, language, backend selection and a model-storage sentinel retained their original bytes. No model weights or personal data were used in this update test.

The original post-publication Actions job remains failed; the corrected local real-channel test passed. Native four-platform VM/runtime/package evidence comes from the source-specific publisher gates. The published-channel test used real processes with synthetic browser heartbeats; it does not establish physical USB, power-loss, GPU, physical cross-computer, signing, notarization or encryption acceptance. Apple Silicon remains in development.

Portable-model problems reported by the user after v4.6 are being addressed separately. This publication record does not claim that those new requirements are implemented or that the full task is complete.

## Subsequent independent Actions confirmation

The corrected read-only workflow [51662076096](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/actions/runs/51662076096) passed in job159693508498 on native Linux runner1000002331. Verifier source7ed713ca2ec6785375eec9e7238f7ffabbec261f checked out the immutable released source074e9c0 and all18 actual public assets. Its real historical and coordinated upgrade assertions passed and artifact17798984131 records the result. The failed original post-job is not relabeled; this is a separate successful verification, with no tag or asset changes.
