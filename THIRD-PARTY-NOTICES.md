# Third-party components

llama.cpp runtime is pinned to official release **b13698**, with **b13170 for macOS Intel**. CPU, Vulkan and Metal
archive names, sizes and GitHub-published SHA-256 digests are recorded in
llama_backend.go, llama_acceleration.go and scripts/package-v46.py. These checks
establish integrity against upstream release metadata; they are not publisher
signature verification. Upstream marks these b-numbered snapshots as prereleases. The application pins a reviewed snapshot and does not automatically track nightly releases. The b13698 continuation includes an upstream MoE loading mmap fix; it still needs this project’s source-specific runtime and package acceptance. macOS Intel retains b13170 because newer official Intel archives are unavailable.

License texts from that pinned source are redistributed under
licenses/llama.cpp-upstream/, including notices for the JSON library, shaderc,
cpp-httplib, hash implementations, Wuffs and included UI components. The main
license is also retained at licenses/llama.cpp-LICENSE. Bundled notices are copied
to prepared runtimes and portable packages. Runtime archives may contain additional
upstream notices, which are kept during extraction.

Ollama remains an alternative, pinned to v0.40.25 in Portable Mode. Its official
distribution is verified against the published asset digest. The installed archive
and runtime retain upstream notices. No GPU drivers are installed or redistributed
by this application. Host Vulkan/Metal/GPU-driver compatibility is separate from
the application and must be checked on the current computer.

Models have their own repository licenses. Downloading GGUF weights does not
grant additional rights. The model's repository and immutable source revision are
recorded for managed downloads; consult the upstream model card/license before
redistribution or restricted uses. Release packages never include user model weights,
private history, memories, settings or credentials.

The application currently stores user memory/history as plaintext. It does not claim
at-rest encryption, anonymity, protection from a compromised host or zero host traces.

The Intel pin's source notices are retained separately in
licenses/llama.cpp-b13170/, with source commit and local file hashes. The application
is built with Go 1.27.5 (BSD license retained) and uses klauspost/compress v1.20.2
for bounded Zstandard decoding (license retained). Runtime archive notices are
preserved. Where available, Windows Authenticode and macOS code-signature checks
are recorded separately from archive hashes. Unsigned/ad-hoc components remain
identified as such; Apple notarization and independent publisher signing of the
application are not claimed.

Pinned notice provenance is checked against the exact upstream file bytes. The
big-integer public-domain notice uses CRLF in both pinned source releases; those
bytes are preserved. Git attributes prevent checkout newline conversion under
licenses/. Tests verify embedded and written notices, and package auditing
verifies every bundled b13170 SOURCE.json file hash. Synthetic corrupted-ZIP
fixtures test rejection; they are separate from real native package acceptance.

Windows llama.cpp additionally requires Microsoft Visual C++ v14 x64 runtime libraries. `windows_crt.json` pins the official 14.52.37029.0 installer, its attached CAB range, the x64 payload and every DLL byte/size. `licenses/Microsoft-VC-Runtime-LICENSE.txt` and `Microsoft-VC-Runtime-SOURCE.txt` retain the applicable terms and provenance. These proprietary Microsoft components are separate from the application MIT license; redistribution is subject to the applicable Microsoft Visual Studio distributable-code terms. Bootstrap downloads directly from Microsoft and never executes the installer. Native Windows tests verify Microsoft Authenticode signatures for the original package and extracted DLLs; package/inference tests check actual loaded module paths, not just the presence of host-installed Visual C++ libraries. Windows Universal CRT and OS DLLs are host operating-system components.
