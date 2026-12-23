# Apple Silicon runner diagnosis — 23 December 2026

Source inspected: `6e114627a87b85f8f084ba36d8286de1e7dcee54`.
Both validation runs were at attempt 2. REST job metadata showed the requested
label `macos-26`, runner ID 0, empty runner name and no executed steps.

| Required check | Run | Job | Observed conclusion |
|---|---|---|---|
| Push native tests | 51354485024 | 158681663887 | Canceled before acquisition |
| PR native tests | 51354500357 | 158682007214 | Canceled before acquisition |
| Dedicated llama.cpp | 51354485024 | 158681663445 | Canceled before acquisition |
| Ollama bootstrap | 51354485024 | 158681663291 | Canceled before acquisition |

The live GitHub annotations for **each** job reported failure to acquire a hosted
runner after multiple attempts, an internal server error, and a capacity-constraint
notice for macOS ARM64. The three push jobs shared correlation ID
`f6ca3b97-4bc5-470b-a366-59fe053d61ff`; the PR job reported
`54accea4-5f17-4cf2-88d5-912616c4d23a`. The acquisition interval was approximately
15 minutes, not an executed application-test timeout. No application step ran.
The available annotations identify hosted-runner acquisition as the failure;
they do not identify a manual cancellation, failed test or concurrency replacement.
Workflow concurrency groups separate push and PR. Account billing/internal service
details are not available and are not inferred from the triggering actor.

The exact-source package run 51354484915, attempt 2, did acquire an Apple Silicon
runner and pass extracted full/bootstrap CPU acceptance. That evidence is useful
but is deliberately not substituted for the four missing checks.

## Supported free alternative

Current primary documentation was inspected on 23 December 2026:

- https://docs.github.com/en/actions/reference/runners/github-hosted-runners
- https://github.com/actions/runner-images/blob/main/README.md

Both `macos-26` and `macos-15` are documented standard ARM64 images; explicit
`macos-15-intel` is x64. `macos-latest` currently selects the same macOS 26 ARM64
family and would not provide a different image. No larger or paid runner is enabled.

The successor requests standard `macos-15` for all ARM64 validation and packaged
acceptance, leaving every existing test mandatory. It adds early checks of actual
process/machine/Go architecture, with source, runner and image evidence in logs.
This is a supported image alternative after verified acquisition failure, not a
promise that capacity exists. Previous macOS 15 queueing remains historical.
Fresh successor results, and later the exact merged-main results, are required.
Canceled jobs never count as successful and native CPU tests do not establish
GPU acceleration, physical USB behavior or physical cross-computer transfer.

## Source 209d3b1 follow-up and isolated third-image probe

The full push/PR/package gates were repeated on macos-15. Windows, Linux x64/ARM64 and macOS Intel runtime and native gates passed, with one successful single-job retry for Intel PR native tests and one for Intel package acceptance. ARM64 requests still executed no steps. A single isolated PR ARM64 retry (run 51385191944, attempt 2, job 158780114024) was canceled unassigned after fifteen minutes; it is not counted as passed. Earlier stalled source-209d3b1 push/package requests were explicitly canceled to permit the sequential retry strategy; those manual cancellations are distinguished from service failures.

Primary runner documentation additionally lists the free standard GA `xcode-27` ARM64 image. An isolated diagnostic branch `diagnostics/v46-runner-xcode27` pins application checkout to 209d3b1 and verifies actual process/machine/Go ARM64 architecture before ordinary tests. Run 51394736499, job 158798279540, requested xcode-27 at 17:29:10 UTC and was canceled at 17:44:11 UTC with runner ID 0, no runner name and no executed steps. Its live annotation explicitly reports failure to acquire a hosted runner after multiple attempts and an internal service error, correlation ID 4191a086-fb9f-4ac0-8708-2649189e9042. The preceding isolated macos-15 PR retry annotation separately reports acquisition failure, correlation ID f4a68f4c-b349-40de-9238-c5405fec98f7, and ARM64 capacity constraints. The probe did not modify the application branch or satisfy any mandatory runtime/package gate. It was not retried identically.

Official image details: https://github.com/actions/runner-images/blob/main/images/macos/xcode-27-arm64-Readme.md . Neither cross-compilation, successful Intel tests nor previous Apple Silicon package success substitutes for the missing exact-source native gates. No paid or self-hosted runner has been activated.
