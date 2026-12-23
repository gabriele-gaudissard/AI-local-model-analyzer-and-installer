# Portable launcher and recovery

Portable Mode remains **Experimental**. In the selected installation directory,
new packages and new portable installations contain one visible native launcher,
`Local AI Universal.exe` (Windows) or `Local AI Universal` (Linux/macOS), and
`.local-ai`, the internal directory. Nothing elsewhere on the drive is hidden or
reorganized. Each package is specific to its OS and architecture.

The launcher opens Chat; use `--advisor` to open Analyzer. Internal role launchers
remain available in `.local-ai`. Runtime, models, portable history/memory,
settings, profiles, logs, caches, update staging and backups live inside that
folder. Explicitly authorized **PC** memories/history remain on that PC.

Windows activation sets the Hidden directory attribute, preserving other
attributes. ZIP extraction programs may ignore the archive's Hidden flag: the
application applies it at activation. Linux/macOS use the dot-directory convention.
This reduces accidental deletion; it is **not encryption**, an access control or
a guarantee against deletion. Do not remove internal files to save space; delete
models from their individual controls in Chat instead.

## Restore Launcher (offline)

Show hidden files temporarily using your file manager:

- Windows: File Explorer → View → Show → Hidden items.
- macOS Finder: Command+Shift+period.
- Linux: commonly Ctrl+H; consult your file manager if different.

Open `.local-ai`, then run **Restore Launcher.exe** (Windows) or
**Restore Launcher** (Linux/macOS). It independently validates installation
identity, manifest format, current-platform binary and SHA-256, then restores the
visible launcher from `launchers/<platform>/LocalAI-Portable[.exe]`. Internet,
Ollama installation and model reinstallation are unnecessary. Existing valid
launchers are left unchanged. Models, chat, memories and destinations are not
modified. Relocated and renamed installation directories work the same way.

An unrecognized file with the launcher's name is preserved. Move it somewhere
safe before retrying. The advanced `--replace` option explicitly authorizes
replacement and first preserves that file in internal backups. A missing or
corrupt payload is an error, not a successful repair: restore a matching verified
package/backup. Recovery cannot restore an entire deleted internal directory
using a helper that was itself deleted. Keep independent backups.

## Existing portable installations

Legacy flat installations continue to run. **Migrate portable layout** closes both
app roles, waits for app-owned engines and mutation leases, snapshots critical
settings/data, then renames only known app directories into `.local-ai` on the
same filesystem. Model weights are not downloaded or duplicated. An installation
identity and durable per-directory journal make an interrupted operation
resumable: show hidden files and run Restore Launcher. New launches are fenced
while migration is incomplete. Unknown files, host data and external services
are preserved. Files whose origin is unknown may remain visible after migration.
Never start an older app version concurrently with a layout migration.

Updates snapshot the visible launcher, Restore Launcher, layout metadata,
application and compatible data together. Successful health checks refresh the
shell; failed/interrupted updates restore the paired snapshot. Unknown external
replacements are not overwritten. If recovery reports a conflict, preserve the
reported file and retry recovery; do not delete the data directory.

## Delete an installed model

The installed-model list beside the model selector has a **Delete model** control
for each row. It opens a confirmation showing the model, backend, storage origin,
size when known and consequences. Cancel/Escape/closing changes nothing. A loaded
app-owned model is stopped/unloaded only after confirmation; active generation
must be canceled explicitly. Unrelated services are never terminated. Loaded
external Ollama models must be managed by their service owner; an inactive
external service model requires separate explicit authorization.

Only the named alias/copy is removed. Shared GGUF/projector files remain while
another registry entry references them. Invalid registries block cleanup. If
metadata deletion succeeds but a file removal fails, a durable cleanup journal
allows retry; the UI reports the partial result. Memory, chat and runtime are
preserved. Removing the active model clears its selection and starts no download.
Using it again requires an explicit compatible import/download.

## Verification boundaries

Native executable, package, offline repair, migration and update tests are tracked
by source commit in the verification report. Directory relocation tests are not
physical USB tests. Hiding/recovery do not protect against a compromised host,
media failure or power loss. Always close the app and then use the operating
system's safe-removal procedure.
