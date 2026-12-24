Local AI Universal v4.6.1 adds coordinated automatic application updates for Analyzer and Chat while retaining all v4.6 features and data formats.

- Shared settings enable startup/periodic checks and verified stable downloads by default; explicit user settings are preserved.
- Analyzer and Chat share one installation-wide download coordinator. Standard updates replace the known application pair together, snapshot application data, verify startup and recover both applications and data after failure.
- Prepared portable updates can activate offline on the next safe restart, including the visible launcher and independent Restore Launcher payload. Active peer interfaces defer application rather than interrupting generation or transfers.
- Manual Standard updates use the same transaction. A prepared update is distinguished from an installed one. Explicit manual retry does not enable disabled automatic settings.
- Platform-scoped caches/scheduling preserve prepared updates when moving a portable drive between compatible operating systems. Shared user preferences remain independent from those caches.
- Recovery journals are bounded and validated. Failed candidates are blocked from repeated automatic activation; explicit reverified retry retains the previous failure record.
- Update workers stop with the interface process; no permanent updater service is installed. Post-update live sessions resume periodic checks.

Portable Mode remains **Experimental**. Stable packages cover Windows x64, Linux x64/ARM64 and macOS Intel. Apple Silicon v4.5 remains Legacy; new Apple Silicon v4.6 is in development until its native runtime and package/bootstrap acceptance is approved. No Intel binary is substituted for ARM64.

Models, conversations, independent AI memories, deletion controls, profiles, backend assignments and PC/USB destinations are retained. External Ollama services and drivers are not updated automatically. No model weights or personal data are bundled. Legacy versions need an initial explicit upgrade before they can use the new coordinator; close both applications during that initial upgrade.

The attached VERIFICATION.json and completed publisher run identify the actual release source and passed gates. Native VM/CPU tests, synthetic transport/directory tests and published-channel verification are distinct. Physical USB transfers, physical power interruption and discrete-GPU acceptance are not claimed. Neither at-rest encryption nor publisher signing/notarization is claimed. Checksums obtained through the release channel do not independently authenticate a publisher.

Previous releases and their assets remain unchanged. Consult the English README, separate Italian guide and third-party notices. Use the operating system safe-removal procedure after application shutdown.
