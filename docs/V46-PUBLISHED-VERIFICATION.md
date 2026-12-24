# Published v4.6.0 verification — 24 December 2026

Release: https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/releases/tag/v4.6

Released source: `bc6f55563dfdde434fcc58a12fa6dd02bf034cc3`.
Publisher: Actions run `51560637816`, attempt 2, conclusion **success**.
PRs #1, #2 and #3 were merged through the normal PR flow. The tag is fixed to
the verified main source. No previous release or asset was overwritten.

| Check | Actual result |
| --- | --- |
| Mandatory exact-main gates | 21 successful native, security, runtime, bootstrap and package gates |
| Published assets | All 18 downloaded independently after publication; API sizes and SHA-256 digests matched |
| Advertised checksums | All 17 matched the downloaded files |
| Source ZIP | All 304 files matched the released Git tree's blob hashes |
| Build metadata | Four Standard executables matched the released commit and unmodified build tree |
| Package audit | 11 ZIPs, 108 pinned notices; no bundled user weights, private data stores or credential files |
| Actual UI captures | 15 images with source/run evidence; simulated storage is identified |
| Previous releases | Seven releases and all 69 original assets unchanged |
| Previous-version upgrade | Published Linux v4.5 helper replaced its executable with this exact candidate, preserving synthetic old config/profile/history/language/backend data and a model-storage sentinel |
| Update channel | Latest stable is v4.6; manifest contains exactly windows-amd64, linux-amd64, linux-arm64 and darwin-amd64 |

The initial Intel llama.cpp job was cancelled without an assigned runner or any
executed steps. GitHub reported hosted acquisition failure and an internal server
error. A single targeted retry acquired Intel runner `1000002158`, passed actual
native inference/bootstrap and allowed the publisher to complete. These two
attempts are not conflated. The alternative-runner PR #4 became unnecessary and
was closed without merging; its branch and diagnostic results were preserved.

Apple Silicon v4.5 remains Legacy. New Apple Silicon v4.6 and coordinated automatic
updates continue on development branches. On update-development source
`5b1acdee966c4264dbfa09c302fd71338fcb1448`, native/runtime checks passed for
Windows x64, Linux x64/ARM64 and macOS Intel, together with four platform package
acceptance checks and dependency security. Two Apple Silicon jobs were cancelled
without an assigned runner. They did not execute native tests and are not passes.

Native hosted VM/CPU tests, cross-compilation, mock HTTP transport, simulated
directories and real published-binary replacement are distinct evidence types.
Physical USB transfers, physical power interruption and discrete-GPU acceptance
are not claimed. Neither at-rest encryption nor publisher signing/notarization is
claimed. The first release is partial progress, not completion of the full task.

See the machine-readable [published verification record](V46-PUBLISHED-VERIFICATION.json)
and the [development audit](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/blob/5b1acdee966c4264dbfa09c302fd71338fcb1448/docs/AUTOMATIC-UPDATES-DEVELOPMENT.md) on its
development branch. The release tag/assets remain immutable as later work proceeds.
