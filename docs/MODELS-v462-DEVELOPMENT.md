# Model management continuation (v4.6.2 development)

These instructions describe the development branch. Stable v4.6.1 remains separately published; do not assume its interface already contains these additions.

## Add a model from Chat

1. Next to Installed models, select Add model.
2. Enter a model name or an owner/repository identifier, search, then select Show files.
3. Select the actual main GGUF and quantization. Review the complete file name and size. Auxiliary MTP heads and multimodal projectors are separate components and cannot replace a main language model.
4. Check compatibility, then choose Download model. The current portable installation writes model files, partial downloads and application staging to the USB installation; Standard uses its local application directory. No full model is downloaded to the PC first when the app is portable.
5. The installed list refreshes after completion. The previous active model and its settings are retained. Select another model explicitly when ready.

For an offline import, use Import model and select one or more local GGUFs. The browser reads the selected files; app-controlled upload staging stays inside the installation. Interrupted uploads remain partial and are not registered as ready; select the source again to retry. Network downloads reuse verified partial files when the source supports Range.

## Files copied into dedicated model folders

The current implementation polls only dedicated folders: application-data/gguf and its inbox subfolder, plus the portable internal models directory and its gguf subfolder. It does not recursively search the computer or inspect Ollama blobs/manifests as GGUF files. A file must remain stable and pass metadata/tensor bounds checks before registration. Unknown user-provided hash filenames are supported; referenced application weights and actual retained backups are excluded from rediscovery. Refresh models checks the list; the manager’s Refresh models also reports discovery/verification state. Invalid or incomplete files remain unregistered and original data is retained.

Version1 import journals recover registration if verified weights reached the destination before the registry write. Recovery verifies hash/size/layout and refuses conflicting identities. Deleting one model does not remove another model’s registered or pending shared-file references.

Split GGUF group support is still incomplete. Individual shards are explicitly rejected rather than advertised as complete models. Copying all shards does not yet establish support; use a compatible single-file model until this requirement is completed. This is an open requirement, not a claim of full model-management completion.

## Storage checks and FAT32

FAT32 allows at most4GiB−1 byte in one file. A256GB USB drive with250GB free can still reject a larger single GGUF. The application checks individual-file size separately from aggregate model size/free capacity, reports read-only and permission failures separately, and never formats drives. FAT32 is accepted when every required individual file fits. exFAT offers broad cross-platform access but lacks journaling; NTFS and native Linux/macOS filesystems have different host support and execution restrictions. Keep verified backups and use safe removal.

## Compatibility and diagnosis

Format, architecture names and a template in metadata are not a successful load test. A bounded metadata preview may identify known unsupported architectures before full download, but full-file integrity, tensor quantization, tokenizer/template behavior, context memory and actual CPU/GPU operation still need local validation. All weights count toward memory estimates for MoE models; active parameter count alone is not model storage or memory demand.

The likely reported IsValorum Qwen3.8/MTP repository separates a14.66GB main file, two auxiliary MTP heads and a projector. The old suffix-only catalog could misidentify an auxiliary head as a complete model. That catalog defect is fixed in the continuation. The user’s exact downloaded file/hash is not confirmed, so this is not proof of the cause of their failure. The large main model has not been run in this executor; its resource requirements exceed the available test storage.

Runtime failures show identified causes where evidence supports them. Show technical details and Copy error details expose bounded sanitized startup diagnostics, runtime version, model/architecture, relevant launch options and actual exit status. Unknown causes stay unknown. Logs remain local to the installation and are never uploaded automatically; API keys are redacted and chat/memory contents are not passed to startup logging.

The reviewed official b13698 snapshot is pinned by archive digest and source commit; upstream marks b-numbered snapshots as prereleases. The app does not follow latest nightlies automatically. Intel retains official b13170. Application-only upgrades preserve an already prepared compatible legacy CPU runtime for offline use. Explicit runtime preparation/repair can install the reviewed newer pin after verification. No GPU drivers or unrelated Ollama services are changed.

See PORTABLE-MODELS-CHECKLIST.md for source-specific tests and remaining installer, split-group, compatibility-estimate, localization, screenshot, package and Apple Silicon acceptance work. These development instructions are not a release approval.
