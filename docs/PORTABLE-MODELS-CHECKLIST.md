# Portable model continuation — 24 December 2026

All preceding specifications remain required. This checklist records new physical-USB feedback separately from assistant-controlled tests.

| Requirement | Implementation | Verification and source | Status / next action |
| --- | --- | --- | --- |
| Preserve workspace | Original workspace accessible; updater reconciled to main 074e9c0e80ecd06411ee702b3bf9e8ca49b8fc29 through verified Git blobs. Private readable recovery archive created before new edits. | Local synthetic base de2ad43; remote history preserved | Complete reconciliation; never equate synthetic commit IDs with remote IDs |
| Published updates | PR #6 merged into main 074e9c0; v4.6.1 published with 18 assets after 21 exact-main gates | Publisher 51656108666 publish job159675957769 passed; post-publication job159676386632 stopped before upgrade scenarios | Correct source-export assertion and rerun real published-channel acceptance; no tag/asset replacement |
| Source export | Packaging intentionally omits downloads/ containing historical binaries | Actual source ZIP has 337 source blobs; only 3 historical downloads excluded | Verification script must follow packaging policy and verify every exported blob |
| FAT32 boundary | Largest-file checks with exact 4GiB−1 limit; no blanket FAT32 rejection; native filesystem/capacity/read-only queries; write probe; structured failures | New local automated boundary/permission/disconnection tests; no physical FAT32 mount tested | In progress: finish UI, localization, extraction and transfer checks, native CI |
| Direct USB installation | Existing new-portable child downloads weights into USB; existing portable Analyzer also uses portable paths | Source inspection, not new end-to-end acceptance | Make actions discoverable and support adding to an existing completed portable destination |
| Add model in Chat | Existing catalog/import/download engines identified | Not implemented yet | Shared accessible manager, search/file selection, download, offline import, refresh; preserve active settings |
| Manual GGUF discovery | Registry-only limitation confirmed | Not implemented yet | Bounded dedicated-folder scan, stable file validation, metadata, duplicates, missing files, split groups |
| Reported Qwen variant | Repository IsValorum/Qwen3.8-35B-A3B-Distill-MTP-APEX-I-MiniPlus-V2.1-Abliterated-GGUF, revision cc30332c425ece39188f457476902fa6ad1938a4 distinguishes main model and MTP heads | Public metadata; exact user-selected file/quantization not yet confirmed | Do not assert the user loaded an auxiliary head without their file/log evidence |
| MTP catalog bug | Auxiliary MTP heads/projectors excluded from normal candidate files; main filenames containing MTP remain valid | Metadata fixture uses reported repository filenames; local Go tests pass | Confirm new file-based/custom-quant selection and native/runtime acceptance |
| Compatibility/runtime | Released runtime b13636, Intel b13170 retained at start of continuation | New official distribution and exact architecture checks pending | Pin recent verified official runtime, conservative compatibility states, metadata/resource checks |
| Diagnostics | Existing runtime captures bounded logs but returns generic load failure | No enhanced diagnosis claimed yet | Sanitized local technical details, actual exit code/classification; unknown stays unknown |
| Localization/UI/docs | Main README English preserved, existing ten UI languages retained | New storage strings still require translations | Complete all new strings and actual running screenshots before release |
| Existing data and features | No intentional schema/profile/history/memory/backend changes in new storage/catalog foundation | Existing full Go suite passed on local dirty source | Repeat affected model, memory, process and updater tests on final commit and packages |
| Apple Silicon | Previous source-specific native passes retained; final full package/bootstrap approval incomplete | Cancelled/unassigned jobs do not pass | Read current runs, obtain authorized native runner and finish acceptance; no unapproved stable ARM64 asset |
| Physical evidence | User reports real Windows USB failure on FAT32, resolution after filesystem change; Qwen3 4B works, reported large model fails | User-provided evidence, not reproduced hardware validation by assistant | No assistant GPU, physical USB, power-loss or cross-computer test claimed |
| Next release | v4.6.1 and previous releases immutable | New changes not yet published | Use a new v4.6.x version after source-specific tests and packaging; partial publication is not full task completion |

## Model-manager continuation checkpoint

- Stable v4.6.1 source074e9c0 remains immutable. PR #8 merged as main20acc71179f7f0b427d9297c37917c839119c6e3 with the entirely English current README/downloads. All18 actual public assets were verified again. The corrected independent published-channel workflow51662076096/job159693508498 passed on an actual Linux runner; original publisher post-job failure remains recorded as failed.
- The first model foundation is remote4467cd6fae700d26e0da220278cb3ec01b08bdda in draft PR #9. Subsequent implementation must be associated with its successor commit and fresh CI, not this foundation hash.
- Chat Add model now implements repository/file search, explicit size review, direct current-installation download, offline multi-file picker upload and installed-list refresh. Existing conversation/config/profile/backend data is preserved by the shared installation helper. The current backend must explicitly be llama.cpp for this new GGUF manager; Ollama and its existing workflows are preserved.
- A dedicated-directory scan waits for stable files, validates tensor bounds/types and registers complete GGUFs. It skips application-hashed retained backups, detects duplicate weights, handles missing files and never scans the whole computer. Version1 import journals recover registration after verified weights are moved; selected deletion clears only that identity’s import journal.
- Pinned source-derived runtime capability names and a bounded in-memory metadata preview reject detected unsupported architectures/components before full download. A metadata preview is not full integrity or inference approval. Quantization, actual memory/context estimates, split groups and all requested compatibility states still need final acceptance/completion.
- Runtime startup diagnosis classifies supported evidence, records an actual exit code when available, redacts local API keys and stores bounded startup-only diagnostics inside the installation. Unknown causes stay unknown. The Chat exposes technical details/copy controls.
- The reviewed official b13698 snapshot (upstream prerelease flag true), commit38eff1303a14f3a2e8fd0f8a3258622b5d633299, is now explicitly pinned for four current architectures. Intel retains official b13170. All20 upstream source notice files were fetched at the exact new commit; the source/hash manifest is bundled. New native/runtime/package gates are required.
- Actual local Linux x64 CPU tests downloaded official Qwen3 4B Q4_K_M (2,497,280,256 bytes, SHA2567485fe6f11af29433bc51cab58009521f205840f5b4ae3a32fa7f92e8534fdf5) directly into a simulated portable directory with spaces/Unicode and ran inference under b13636. Reusing the same weights, inference also passed under b13698. Synthetic independent settings/profile/history/memory storage sentinels remained byte-identical while adding the model. These were development binary tests, not final-commit/package certification or physical USB evidence.
- Local Chrome wrapper lacked its actual binary; the Playwright CDN returned403. An official Google Chrome payload was extracted privately without system installation but this executor denies its AF_UNIX singleton socket. No reconstructed screenshot is substituted. A new native CI browser test exercises actual controls/API import with explicitly synthetic catalog/tensors and captures actual running screenshots.
- The candidate version is4.6.2; it is not published by this checkpoint. The new five-platform workflow includes real llama.cpp/Ollama, recovery, browser and full/bootstrap acceptance. Apple Silicon remains unapproved until that exact source passes native and package checks.

### Still open; do not mark complete

1. Run the new exact-source CI and fix actual failures. Repeat Qwen regression on the committed source; retain separate old/new runtime evidence.
2. Complete direct selection/reuse of a completed portable destination from the Standard installer. The existing current-portable Chat addition path is implemented; it does not by itself prove the Standard-to-existing-portable path.
3. Implement safe split-GGUF group registry/runtime/update/delete/migration handling. Individual shards are currently rejected explicitly, never shown as complete models.
4. Complete hardware/context/quantization compatibility estimates and the remaining localized recovery/error states. Do not equate an architecture-name table with successful inference.
5. Update the actual installer/package/screenshots, English guides/changelog and final audit only for verified behavior. The user’s exact selected large GGUF/quantization has not been confirmed. Its likely14.66GB main file exceeds this executor’s available storage; no large-model inference is claimed.
6. Finish Apple Silicon source-specific native/full/bootstrap approval and stable publication, then all-platform published-asset/update verification. Preserve all earlier memory/lifecycle/update/data requirements.

No TASK FINITA claim is justified.

### Offline runtime continuity correction

An application-only update must not force a new CPU download before offline chat. The continuation therefore recognizes a previously prepared official b13636 CPU runtime and retains it until explicit successful preparation/repair of b13698. Platform-scoped selected-version records are committed only after verification; canceled preparation keeps the prior pin. New full packages retain the current pin and CPU payload. Marker/header fixtures test this selection separately from real Qwen inference. A real offline legacy-runtime round trip and final-source CI are still due.

The local browser limitation is now established as an executor AF_UNIX socket denial, not an application test failure. Do not retry the same Chrome invocation; use the authorized native CI browser job for actual UI screenshots and acceptance.

### Source85880af9 CI findings and successor corrections

The four full/bootstrap package jobs passed on Windows/Linux x64/Linux ARM64/macOS Intel. Native runtime jobs passed on Windows/Linux ARM64/macOS Intel; the native Apple Silicon job eventually acquired runner1000002350 and was still running when inspected. These are source85880af9 results only; the ARM64 package job remained queued.

PR validation exposed a real new shutdown race: automatic model discovery briefly occupied the generic foreground-operation flag and an immediate Exit could be rejected. Discovery now uses an explicitly cancellable background-operation classification; foreground generation/download confirmation remains required. Startup scanning begins after interface readiness. Local native paired-update/restart and package-consent acceptance passed after this correction; all successor gates must be rerun.

The Linux browser regression stopped on an old unscoped dialog selector after the new persistent hidden model-manager dialog was added. The successor scopes existing chat/model/forgetting assertions to dialog[open], retaining all destructive-action and preservation checks. No failed check is reclassified as passed.

An additional source review found that Verify/repair removed the old runtime marker before a possible newer-runtime download failure. Repair now stages and verifies replacement components without invalidating the working marker first; a failed explicit preparation retains the selected offline CPU pin. This correction still needs real offline/native successor acceptance.

The successor workflow groups each source SHA separately. This preserves still-useful older ARM evidence without serializing every new four-platform check behind an older unassigned ARM job. It does not cancel tests, relax gates or allow a result from one source to certify another. Local native Standard paired update/restart, portable success/failure rollback, interrupted recovery, offline activation/rollback and package consent all passed on the shutdown-corrected development source (107.769s total). Final-source CI must confirm them on each required platform.

## 25 December continuation and user clarification

The user confirmed that the originally failing large model was model-specific and other models work. Do not attribute that user report to a demonstrated general runtime defect. The independently confirmed auxiliary-file catalog bug remains a valid separate fix.

New mandatory requirement: automatically integrate a chat template supplied by the selected model during installation/import. Preserve embedded templates; resolve model-provided local sidecars or commit-pinned publisher configuration where available; retain provenance and weight integrity, work offline with provided local files, and never invent a generic template for an unknown format. Missing/gated/ambiguous templates need honest actionable handling. This requirement remains in progress until implemented and tested with actual inference.

Source85880af9 subsequently passed native Apple Silicon Go/race/update/runtime/bootstrap acceptance in job159706400820 on runner1000002350 and its full/bootstrap package acceptance in job159707725573 on runner1000002351. This closes those source-specific infrastructure gaps, but does not approve the known-failing source85880af9 or certify later shutdown/runtime/template changes. All mandatory successor checks remain required before stable publication including ARM64.

### Automatic template implementation and CI correction

The template successor implements GGUF embedded/named defaults, bounded offline local sidecars, commit-pinned publisher configuration and one explicit quantization-source hop. Provenance/digests are stored additively in the existing model registry. The original weights remain unchanged. Actual llama.cpp flags consume the provided template, with portable-local hash-checked cache regeneration. The installer, update flow and offline browser bundle import share this implementation; ambiguous/missing templates do not receive a guessed fallback.

Local Go/race/vet and real Linux CPU SmolLM2 sidecar inference passed on the development binary. The inference fixture changes only the template metadata key, preserving tensor offsets/content, and supplies the original publisher template. Real memory save, optional chat-memory deletion, forgetting and active-generation model deletion also passed. This is a development-binary baseline; its successor commit and actual packaged targets require fresh CI.

On source3baa515, dedicated workflow51756908826 completed all five native/runtime jobs, real llama.cpp and Ollama bootstrap/inference, and all five full/bootstrap package jobs, including native macOS ARM64 runners1000002370/1000002372. The PR validation independently exposed two acceptance-fixture errors: a Playwright dialog event had accidentally been renamed to a CSS selector, and the Windows coordinator restart fixture hardcoded4.6.1 despite the current4.6.2 binary. The successor restores the actual dialog event and derives fixture version from release-config.json. Tests are retained; failed source3baa PR checks are not relabeled as passed. Source-specific fresh runs remain necessary.
