# Knox deployment guidance

Read `README.md` before changes. The user explicitly selected direct LAN access without a Knox login. All allowed LAN clients act as `lan-admin`; this is not individual authentication or per-project authorization. Never expose the listener publicly or add a wildcard CORS policy. Network checks must use the actual peer address, never untrusted forwarded headers.

Run `go test ./...` and build the Docker image for code changes. Verify create/read, version promotion, read-back after restart, and the database backup before claiming an operational migration. Do not restart unrelated Unraid containers. The Compose Manager registration must use the same pinned images and absolute build context as the deployed source.

Never put secrets, private TLS material, database dumps, or source secret-file contents in this repository, tool output, or chat. Runtime material belongs in `/mnt/user/appdata/knox/secrets` and its private recovery copy at `~/code/secrets_notes_scripts/knox-bootstrap`. Do not replace the encryption key while encrypted records depend on it.

This Mac's client is `~/.local/bin/knox`. It reads `~/.config/knox/config.json` and verifies the server with `~/.config/knox/ca.crt`. `knox get` prints plaintext; capture its output in memory, or use `scripts/knox_secret.py SECRET_ID --verify`. Shared tester secrets are `testing:mailbox` and `testing:smtp`; project CSV IDs are documented in each project's AGENTS.md and the private import manifest. Pending account statuses remain pending after import.

The import keeps source files and encrypted tester files as fallbacks. Imported snapshots are not automatically synchronized. Knox bootstrap files are deliberately excluded from importing into Knox so recovery does not depend on the service being operational.

<!-- BEGIN:knox-ca-bootstrap -->
## Knox client setup from the LAN service

Open `http://192.168.1.176:9080/`. This public bootstrap service serves the CA certificate and native CLI installers for Windows, Ubuntu, and macOS (x64 and ARM64). The vault remains at `https://192.168.1.176:9443`, with no Knox login for permitted LAN devices; all such devices have full vault access.

Download the appropriate script, inspect it, and **verify its SHA-256 against the trusted repository values below before running it**. Never pipe an HTTP download directly into a shell. The checksum page on the same HTTP service is not an independent trust source.

| Platform | Download path | Installer SHA-256 |
| --- | --- | --- |
| macOS | `/setup-macos.sh` | `ba291f90569b900a73b969c6f7431072c427598f8b5d2370a6e5118ed1ba8bc3` |
| Ubuntu | `/setup-ubuntu.sh` | `97ae08c21b1de35e319da38514735e5b28eea5765225654a627f8022ec5d55f6` |
| Windows | `/setup-windows.ps1` | `a3379f6d10244b65980a528f283c5decb27b73171cafc82c2e4c47dd712c5101` |

For macOS/Ubuntu, download with `curl --noproxy '*' --fail --output setup-PLATFORM.sh http://192.168.1.176:9080/setup-PLATFORM.sh`, replacing PLATFORM. Check using `shasum -a 256` on macOS or `sha256sum` on Ubuntu. After an exact match and inspection, run `bash setup-PLATFORM.sh`. Ubuntu requires Bash, curl, and OpenSSL.

For Windows, download `http://192.168.1.176:9080/setup-windows.ps1`, check `(Get-FileHash .\setup-windows.ps1 -Algorithm SHA256).Hash` against the table, inspect it, then run `.\setup-windows.ps1` in PowerShell under the machine's execution policy. Do not globally weaken that policy.

The installers pin the public certificate and platform binary hashes. They install `knox` (`knox.exe` on Windows) into `~/.local/bin`, and CA/config into `~/.config/knox`. Add the binary directory to user PATH if needed. Existing configuration is preserved; a conflicting CA is rejected. They do not install the CA into system/browser trust stores. Set `KNOX_CONFIG` only when intentionally using an alternate configuration.

The public CA is available at `/ca.crt`. Its **PEM-file SHA-256** is `f8dd696654900011928039fe0335b7b00db1d1e2c2808ea9886af16d40c38cf5`. This is a public trust certificate, not a decryption key or login credential. Private CA/server keys, database encryption material, and vault values must never be served by the bootstrap service.

macOS Apple Silicon and Ubuntu ARM64 installation and live HTTPS access were exercised. The other binaries cross-compiled successfully; native Windows, Intel Mac, and Ubuntu x64 execution remain unverified. On rebuild or CA rotation, verify the new artifacts through a trusted administrative channel and update these pins before distributing installers.
<!-- END:knox-ca-bootstrap -->
