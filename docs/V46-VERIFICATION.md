# v4.6 verification matrix

This file describes the release gates and evidence categories. A passing result
belongs to the exact source SHA of its Actions run, never to a later changed source.
The final publication workflow reruns validation and package acceptance on the
actual main commit it tags. It refuses to overwrite an existing v4.6 release.

| Category | Gate / evidence | What it establishes |
|---|---|---|
| Go unit/regression tests | `go test -v ./...` on five native runners | Storage, memory, profiles, catalog, update/lifecycle logic |
| Static analysis | `go vet ./...` | Available Go static checks |
| Race detection | `go test -race ./...` on native runners | Races exercised by the tests, not all possible races |
| Dependency security | Pinned govulncheck v1.11.0 | Reachable known-vulnerability scan at execution time |
| Native update integration | `LOCALAI_UPDATE_INTEGRATION=1` tests | Actual helper/new-binary execution, successful health trial, failed-health rollback and interrupted executable/data recovery |
| Packaged activation | Native integration test | First-launch cancellation before host/destination mutation; explicit acceptance and unique installation ID |
| Real llama.cpp | `test-llama-real.cjs` | Managed bootstrap, CPU inference/streaming, benchmark, stop/recovery, shared-file deletion and unload/reload |
| Real selected portable install | `test-portable-llama-bootstrap.cjs` | Live candidate selection, direct portable model download, runtime preparation and CPU chat |
| Real multimodal | `test-multimodal-real.cjs` on Linux x64 | Actual verified small vision model + projector CPU inference |
| Real Ollama bootstrap | Native bootstrap matrix | Official archive download/extraction, isolated engine, model pull, generation and controlled shutdown |
| Standard Ollama ownership | `test-standard-owned.cjs` | App-owned shared engine and final-role cleanup; existing external services are not killed |
| Real extracted packages | `test-packaged-portable.cjs` | Exact ZIP activation, bundled runtime use with Internet proxy blocked, CPU inference, Unicode relocation and process exit |
| Browser fixtures | `test-suite.cjs` with synthetic Ollama | UI/model/history/profile regression, IME, failed-draft preservation, popup and deletion cancellation |
| Real browser UI | `capture-v46-real.cjs` | Actual selected-model portable installation, real CPU chat, destinations, memory origins/conflicts, small-screen dialog and shutdown screenshots |
| Native Windows UI | `capture-v46-native.ps1` | Actual window, visible experimental label, duplicate launch and close; screenshots only when capture succeeds |
| Cross compilation | Five Go targets | Compilation only |
| Package privacy/integrity | `audit-packages.py`, SHA256SUMS, UPDATE-MANIFEST | Fresh portable identities, no included user/model databases or weights; artifact hashes and target/schema matching |

Native runner targets: Windows x64, Linux x64, Linux ARM64, macOS Intel and macOS
Apple Silicon. ARM64 now requests the supported standard `macos-15` image;
Intel remains explicitly `macos-15-intel`. Before testing, the workflow verifies
the actual OS, Node process architecture, Unix machine architecture and native
Go host/target (where Go is used); Apple Silicon must report ARM64 hardware.
The recorded source SHA, runner and image version appear in the job log.
This changes image selection after an observed hosted-runner acquisition failure,
not the required tests. See [V46-APPLE-SILICON.md](V46-APPLE-SILICON.md).
A queued/canceled job is never passed.

The final release includes a source/run verification record generated from its
actual GitHub Actions job results. Consult that record and the run logs for the
published commit. Until that publication succeeds, stable remains v4.5.

Historical evidence: source `fe4c8d10f396552cb4e8dfd99f8f9fad851d703d`, run
[51193212655](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/actions/runs/51193212655),
had passed native Go/static/race checks on Windows, Linux x64/ARM64 and macOS Intel,
and real llama.cpp bootstrap/inference on those four targets when inspected.
Real Ollama bootstrap had passed Windows and Linux x64/ARM64. Apple Silicon was
still queued. These results are historical; subsequent source changes need new runs.

Local Linux development also executed Go tests/vet/race, actual llama.cpp CPU
inference, selected-model portable installation, native update/rollback/recovery,
and govulncheck. The local browser installation was blocked by a 403 from its CDN;
CI performs the real browser checks rather than treating that failure as a pass.

Not available in this workspace: physical USB/SSD removal or power-loss tests,
physical transfer between two computers, physical Windows/macOS machines, and
NVIDIA/AMD/Intel discrete GPU inference. CPU CI tests and relocated directories do
not verify those categories. Metal offload is reported only if an actual native
runner runtime log shows nonzero offloaded layers; otherwise GPU remains unverified.

Fault-injection tests cover insufficient space, corrupt snapshots/records, changed
sources, interrupted transfers/writes, schema mismatches, stale revisions and pipe
loss. They do not prove immunity to damaged media, unexpected power loss, every
filesystem, every driver or a compromised host.

## Recovered-workspace source f47e7c2 baseline

Source f47e7c289c94f920a33e8e4925f018f473f5d19a ran validation
[51324506460](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/actions/runs/51324506460)
and packaging
[51324506806](https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer/actions/runs/51324506806).
All five real llama.cpp and real Ollama bootstrap jobs passed; native Windows,
Linux x64/ARM64 and Apple Silicon, multimodal, dependency scan and real browser
jobs passed when inspected. Intel native remained pending at that inspection.
Full extracted Windows/Linux packages passed offline Restore Launcher, actual
interface launch, CPU/fallback and relocation. The subsequent bootstrap test
failed because the test expected an HTTP rejection for a streamed JSON error;
the application correctly rejected missing consent without modifying the target.
The harness now checks the parsed API result and passes locally with actual
bootstrap/download/inference. Later selected-identity UI/API, error handling and
localization changes require another exact-source run. These are historical
results, not the final release verification.
