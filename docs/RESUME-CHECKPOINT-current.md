# Development continuation checkpoint — 23 December 2026

Version 4.6.0 in development; branch development/v4.6; existing draft PR #1.
Stable v4.5 is preserved. No v4.6 merge, tag or stable publication is claimed.
All previous specifications remain applicable; see specifications/v46-completion.md,
V46-FINAL-AUDIT.md, COMPLETION-CHECKLIST.md and the PR's current exact-head results.

## Workspace recovered and reconciled

Original environment: 6aa68389958481918e8c56799f760904.
Workspace: /workspace/scratch/1ae15bdceef2; repository: repo/.
Access to the actual original repository and Git metadata was verified again after
the interruption. Its six pending correction files were read, compared and backed
up privately with the entire repository. Every regular member of the 1,217-entry
archive was read back. Earlier recovery archives are retained outside Git. Never
publish private backups, credentials, memories, conversations or user model files.

No AGENTS.md was found in the repository or ancestors; user project instructions
apply. No reset, clean, blind pull, checkout overwrite or force push was used.
The local history is synthetic and must not be equated to remote ancestry or pushed
over it. Preserve 51 historical remote files absent from the synthetic checkout by
building curated successor Git trees on the verified remote tree.

The five formerly uncommitted checkpoint files exactly matched remote 6e114627.
They were reconciled rather than reconstructed twice. Current pre-correction local
HEAD 83d76376f642f10eafaf8aba8f0b748dbd992508 corresponds to remote application head
9d81de0420c763256d866ac3dc380d990a0d58e7, tree 82d66bb3da7c9910959d81b632dfd3ec9d843c4f.
Private mapping files outside Git retain all earlier local/remote relationships.
The current successor consolidates the pending corrections below; obtain its exact
remote SHA from PR #1 and associate fresh Actions results with that SHA.

## Consolidated Windows dependency correction

Final inspection of the source-209d3b1 candidate's actual Windows PE files found
missing app-local Microsoft CRT DLLs that host-installed CI software had masked.
Never publish those old candidates as fully self-contained Windows packages.

Source 9d81de0 adds a pinned original Microsoft 14.52.37029.0 x64 download, all twelve
DLL hashes/sizes, nonexecuting CAB extraction, app-local dependencies in CPU/Vulkan
full packages, cached repair, cache migration, licenses and actual loaded-module
path checks. Its Standard and portable bootstrap real CPU inference passed and
confirmed the three required CRT modules loaded from the application runtime.
However, its native Unicode/recovery check and package audit failed. Those failures
are real and are not represented as passes.

The successor fixes:

- Windows PowerShell inheriting incompatible PowerShell 7 module paths: signature
  helpers select Windows system modules and keep signature checks mandatory.
- expand.exe rejecting absolute Unicode arguments: use ASCII relative names in
  the Unicode staging working directory; never execute the Microsoft installer.
- Missing technical diagnostics and unbounded signature calls: retain diagnostics
  and use a bounded, cancelable verification process.
- Package dependency auditing after ZIP closure: validate inside the open archive.

The isolated diagnostic on commit 8ae2b5a4388d0aea94dc7867af74ac0a0d505dde,
run 51399522064/job 158814904619, passed actual Microsoft signature validation,
Unicode extraction, interrupted/corrupt offline cached repair, operation without
cache/network when all dependencies exist, explicit missing-component failure and
staging release. The diagnostic is not a replacement for full successor-head CI.

## Apple Silicon evidence

Original source-6e jobs failed before acquiring macos-26 runners. Actual live job
annotations reported hosted acquisition/internal service errors and capacity
constraints; correlation IDs are retained in V46-APPLE-SILICON.md.

Supported free macos-15 was selected without removing any gate. On source 209d3b1,
an isolated PR retry still failed acquisition after fifteen minutes. Its annotation
reported correlation f4a68f4c-b349-40de-9238-c5405fec98f7. A distinct free standard
xcode-27 diagnostic (51394736499/job 158798279540) also acquired no runner, reporting
internal service correlation 4191a086-fb9f-4ac0-8708-2649189e9042. It was not retried
identically and did not waive required runtime/package checks.

After resumption, source-9d81de0 PR native Apple Silicon job 158810046570 had actually
passed on ARM64 runner 1000001865. The corresponding push native, dedicated llama.cpp
and Ollama Apple Silicon jobs were canceled unassigned. Intel native/llama results
were successful, while that source's Intel Ollama job was also unassigned/canceled.
Do not infer permanent capacity failure or substitute an Intel/cross-build result.
All mandatory successor-head checks and then exact-main release gates remain due.

## Results and next concrete steps

Source 9d81de0:

- Push validation 51398123486: Linux x64/ARM64 native, security/cross-build, real
  Windows/Linux/Intel llama.cpp, Linux multimodal, Windows/Linux Ollama passed.
  Windows native CRT check failed; three ARM64 push gates and Intel Ollama did not
  acquire runners. Inspect exact job results rather than the overall run badge.
- PR validation 51398133159: Linux x64/ARM64, Intel and ARM64 native, security and
  cross-build passed; Windows CRT check failed. Runtime jobs skipped by PR event
  are not claimed tested.
- Package run 51398123490: assembly/checksums succeeded; dependency audit failed
  from the ZIP lifetime bug, so acceptance jobs were skipped. Not releasable.

For the consolidated successor, run all applicable native/runtime/package gates,
download its exact candidates, verify checksums/source/schema/notices and inspect
actual extracted full/bootstrap CPU operation, launcher recovery, Unicode moves,
privacy and loaded CRT module paths. Preserve existing memory deletion selection,
chat destinations, hybrid continuity, process ownership and update rollback tests.

When every mandatory check passes: mark PR ready, merge normally, identify actual
main SHA, let the gated main publisher validate that source, create a new stable
v4.6 without modifying previous releases, then download and verify all published
assets. Publication is already authorized. No additional confirmation is needed.

If hosted ARM64 acquisition remains the only external impediment after independent
work is complete, update PR #1 with the exact source/run/job/annotation evidence,
avoid identical retries without changed conditions and retain a precise checkpoint.
Do not write TASK FINITA before actual stable publication and asset verification.
Physical discrete GPU, USB, power-loss and physical two-computer testing are not
available in these VM/directory tests. Application signing/notarization and at-rest
encryption are not claimed.
