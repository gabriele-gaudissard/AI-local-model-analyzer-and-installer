# Model management continuation (v4.6.2 development)

These instructions describe the development branch. Stable v4.6.1 remains separately published; do not assume its interface already contains these additions.

## Add a model from Chat

1. Next to Installed models, select Add model.
2. Enter a model name or an owner/repository identifier, search, then select Show files.
3. Select the actual main GGUF and quantization. Review the complete file name and size. Auxiliary MTP heads and multimodal projectors are separate components and cannot replace a main language model.
4. Check compatibility, then choose Download model. The current portable installation writes model files, partial downloads and application staging to the USB installation; Standard uses its local application directory. No full model is downloaded to the PC first when the app is portable.
5. The installed list refreshes after completion. The previous active model and its settings are retained. Select another model explicitly when ready.

For an offline import, use Import model and select one or more local GGUFs. Embedded chat templates are integrated automatically. If a local file does not embed its template, select the model-provided chat_template.jinja or tokenizer_config.json together with the GGUF. Import one model per generic template, or provide a separate filename.chat_template.jinja for each model. The browser reads the selected files; app-controlled upload staging stays inside the installation. Interrupted uploads remain partial and are not registered as ready; select the source again to retry. Network downloads reuse verified partial files when the source supports Range.

## Files copied into dedicated model folders

The current implementation polls only dedicated folders: application-data/gguf and its inbox subfolder, plus the portable internal models directory and its gguf subfolder. It does not recursively search the computer or inspect Ollama blobs/manifests as GGUF files. A file must remain stable and pass metadata/tensor bounds checks before registration. Unknown user-provided hash filenames are supported; referenced application weights and actual retained backups are excluded from rediscovery. Refresh models checks the list; the manager’s Refresh models also reports discovery/verification state. Invalid or incomplete files remain unregistered and original data is retained.

Version1 import journals recover registration if verified weights reached the destination before the registry write. Recovery verifies hash/size/layout and refuses conflicting identities. Deleting one model does not remove another model’s registered or pending shared-file references.

Split GGUF group support is still incomplete. Individual shards are explicitly rejected rather than advertised as complete models. Copying all shards does not yet establish support; use a compatible single-file model until this requirement is completed. This is an open requirement, not a claim of full model-management completion.

## Storage checks and FAT32

FAT32 allows at most4GiB−1 byte in one file. A256GB USB drive with250GB free can still reject a larger single GGUF. The application checks individual-file size separately from aggregate model size/free capacity, reports read-only and permission failures separately, and never formats drives. FAT32 is accepted when every required individual file fits. exFAT offers broad cross-platform access but lacks journaling; NTFS and native Linux/macOS filesystems have different host support and execution restrictions. Keep verified backups and use safe removal.

## Compatibility and diagnosis

Format, architecture names and a template in metadata are not a successful load test. A bounded metadata preview may identify known unsupported architectures before full download, but full-file integrity, tensor quantization, tokenizer/template behavior, context memory and actual CPU/GPU operation still need local validation. All weights count toward memory estimates for MoE models; active parameter count alone is not model storage or memory demand.

The likely reported IsValorum Qwen3.8/MTP repository separates a14.66GB main file, two auxiliary MTP heads and a projector. The old suffix-only catalog could misidentify an auxiliary head as a complete model. That catalog defect is fixed in the continuation. The user subsequently confirmed that the failure concerned that specific model and other models work. The exact downloaded file/hash is not confirmed; the independent catalog defect is not presented as the cause of that report. The large main model has not been run in this executor; its resource requirements exceed the available test storage.

Runtime failures show identified causes where evidence supports them. Show technical details and Copy error details expose bounded sanitized startup diagnostics, runtime version, model/architecture, relevant launch options and actual exit status. Unknown causes stay unknown. Logs remain local to the installation and are never uploaded automatically; API keys are redacted and chat/memory contents are not passed to startup logging.

The reviewed official b13698 snapshot is pinned by archive digest and source commit; upstream marks b-numbered snapshots as prereleases. The app does not follow latest nightlies automatically. Intel retains official b13170. Application-only upgrades preserve an already prepared compatible legacy CPU runtime for offline use. Explicit runtime preparation/repair can install the reviewed newer pin after verification. No GPU drivers or unrelated Ollama services are changed.

See PORTABLE-MODELS-CHECKLIST.md for source-specific tests and remaining installer, split-group, compatibility-estimate, localization, screenshot, package and Apple Silicon acceptance work. These development instructions are not a release approval.

## Automatic model-provided chat templates

The installer preserves embedded GGUF templates, including a named default. When an online model lacks one, it checks that model’s commit-pinned chat_template.jinja, tokenizer_config.json or chat_template.json. An explicit, unambiguous quantization-source declaration can identify the original model repository; a fine-tune’s base is never silently substituted. Source revisions and template/content hashes are retained. Git blob or LFS hashes are checked when provided; HTTPS and a recorded local digest are not a publisher signature.

Offline native import and dedicated-folder discovery read only known adjacent sidecar names. Browser import streams explicitly selected model and template files into the selected installation; it does not use a host temporary directory or read unselected PC files. An embedded template takes priority. Missing, invalid or ambiguous templates stop registration with an actionable message, without inventing a generic format. Existing nonempty templates are preserved during repeat imports; a missing legacy registry template can be repaired with a backup.

The runtime receives the actual template through its supported chat-template option. JSON configuration is decoded, not copied as escaped Jinja text. Portable template caches stay inside the installation and are rebuilt from verified registry content if needed. Weight files are not rewritten. Adding a template cannot make an unsupported architecture, tokenizer, quantization or oversized model compatible.

Verification: unit tests cover named/default/ambiguous templates, offline sidecars, source provenance and immutable hashes, corruption, portable paths, partial import preservation and wrong-file selection. A real Linux CPU test uses the original published SmolLM2-135M weights plus an explicitly modified metadata-key fixture and its original model-provided sidecar; actual inference passed. This is separate from unchanged Qwen3 4B regression and physical USB/GPU tests. Final-source native/package checks remain required.
