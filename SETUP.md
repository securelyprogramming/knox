# Programming Securely setup

The background and deployment walkthrough are in [Setting up Pinterest Knox on Unraid with LAN client installers](https://www.quentinmayo.com/2026/10/09/setting-up-knox-on-unraid/). This guide provides the commands for installing clients and starting the deployment from this fork.

## Install a client for the existing LAN deployment

Clone this repository through authenticated HTTPS and inspect the setup script. The scripts use the installer hashes recorded in the deployment source. The downloaded installers then verify both the public CA and the native binary, preserve existing configuration, and check HTTPS connectivity.

### Windows

Install Git for Windows if `git --version` fails. Connect to the trusted home LAN, open PowerShell, and clone the fork:

```powershell
git clone https://github.com/securelyprogramming/knox.git
cd knox
```

From that directory, inspect `scripts/setup-windows.ps1`, then run:

```powershell
.\scripts\setup-windows.ps1
knox keys
```

If Windows execution policy requires it, invoke the inspected script with a process-scoped policy:

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\scripts\setup-windows.ps1
```

The installer selects x64 or ARM64 automatically. It downloads and verifies the native executable and public CA, creates your user configuration, and checks the HTTPS connection. Run `Get-Command knox` in a new PowerShell window to confirm PATH.

### macOS

Open Terminal. Check `git --version`. If macOS prompts for Command Line Tools, complete that installation first. Connect to the trusted home LAN and run:

```bash
git clone https://github.com/securelyprogramming/knox.git
cd knox
```

Inspect `scripts/setup-unix.sh`, then run:

```bash
bash scripts/setup-unix.sh
export PATH="$HOME/.local/bin:$PATH"
knox keys
```

The installer selects Apple Silicon or Intel automatically. To keep the PATH setting for new Terminal windows using the default zsh shell, add it once:

```bash
grep -qxF 'export PATH="$HOME/.local/bin:$PATH"' ~/.zprofile 2>/dev/null || \
  printf '%s\n' 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile
source ~/.zprofile
command -v knox
```

Ubuntu users can use the same installer and add that PATH line to their shell's profile.

### Verify and use the client

`knox keys` lists key names. Retrieve a specific secret only when you need its plaintext value:

```sh
knox get YOUR_SECRET_ID
```

If setup preserves an existing configuration, check that its host is `192.168.1.176:9443` and its CA path points to the installed `ca.crt`. A missing command usually means the terminal needs to be reopened or `~/.local/bin` added to PATH. A certificate failure requires checking the configured CA and server certificate validity. See the Tailscale section below for the `Forbidden` error.

Windows setup adds the binary directory to the user PATH. Open a new terminal afterward. Linux requires Bash, curl, OpenSSL, and sha256sum. macOS can use shasum. Windows requires PowerShell and curl.exe. x64 and ARM64 binaries are available.

The existing API is `https://192.168.1.176:9443`. Public downloads use `http://192.168.1.176:9080`. Configuration is in `~/.config/knox/config.json`, with `ca.crt` beside it. The executable is in `~/.local/bin`. All clients allowed by this deployment's network policy receive administrator access to every secret. Use it only on the trusted LAN described in the deployment README.

Installer hashes are specific to the currently published bundle. A mismatch requires checking the new bundle through an authenticated administrative channel and updating the pins in both setup scripts and deployment documentation.

## Tailscale and Forbidden responses

`invalid character 'F' looking for beginning of value` can mean the server returned `403 Forbidden`. Tailscale subnet routes can send traffic to `192.168.1.176` through a peer outside the Knox allowlist, even while Ethernet is connected. Check Windows routing:

```powershell
Find-NetRoute -RemoteIPAddress 192.168.1.176
```

Temporarily disconnect Tailscale while using the local Ethernet connection, then retry `knox keys`. For an enduring routing change, configure the route on the client or review the actual network peer and the deployment allowlist. Keep certificate verification enabled.

## Start the existing Unraid deployment

Prerequisites are Docker Engine and the Compose plugin. Clone the fork to a new directory on Unraid, keeping existing runtime material in `/mnt/user/appdata/knox/secrets`, PostgreSQL data in `/mnt/user/appdata/knox/postgres`, and the public CA in `/mnt/user/appdata/knox/public/ca.crt`.

```sh
git clone https://github.com/securelyprogramming/knox.git
cd knox
sh scripts/setup-unraid.sh
```

This builds and starts the `knox` Compose project with its existing container names. Coordinate with any existing Compose Manager registration before starting it. Update that registration to the new absolute `deploy/unraid` path if adopting this checkout. The script requires existing runtime material and checks container health using Compose `--wait`.

## Provision a fresh installation

The supplied wrapper and installers are configured for `192.168.1.176` and `192.168.1.0/24`. For a different network, update the Compose bind addresses and labels, API allowlist, bootstrap server allowlist, installer templates, bootstrap page, and certificate IP together. Review `deploy/unraid/README.md` for the storage and access model.

On a trusted Linux or macOS administrative machine with Python 3 and venv, generate recovery material into a new directory outside this repository:

```sh
python3 -m venv .venv
.venv/bin/pip install -r deploy/unraid/requirements.txt
.venv/bin/python deploy/unraid/scripts/bootstrap.py \
  --private-dir "$HOME/knox-recovery" --server-ip 192.168.1.176
```

Securely transfer only `ca.crt`, `server.crt`, `server.key`, `encryption.key`, and `postgres-password` to the Unraid runtime directory. Keep the private CA key and recovery copy separately. Set the runtime directory owner to `root:10001` and mode 750, and those five files to `root:10001` and mode 640. Copy the public `ca.crt` into `/mnt/user/appdata/knox/public/ca.crt` with mode 644.

A fresh CA has a new SHA-256. Before building, update the pinned public CA hash in `deploy/unraid/cmd/ca-server/main.go` and both installer templates under `deploy/unraid/bootstrap`. Build the bootstrap image, extract `/assets/SHA256SUMS.txt` from that image through Docker, and update the installer pins in this repository's setup scripts, deployment `AGENTS.md`, and bootstrap checksum manifest. Publish the matching bootstrap image and clients together. The renderer embeds the newly built binary hashes automatically.

The server certificate expires after one year. Preserve the original database encryption key when renewing TLS or migrating a database. Database dumps require that key for recovery. Follow the backup and restore procedure in the deployment README.

## Source and validation

The root contains the Pinterest library and original development examples. The Unraid wrapper is a separate Go module under `deploy/unraid`, imported from `securelyprogramming/unraid-dev-environment-setup` at commit `7727b9b30dc74971a4f5408a8d533093e2ac8159`. It retains its tested Pinterest dependency pin. To test changes to the root library with this wrapper, use a local Go replace directive or explicitly update the dependency after reviewing compatibility.

The `Unraid deployment` GitHub Actions workflow tests the wrapper, validates Compose, builds both images, and checks setup script syntax. Native installer execution requires a permitted device on the deployment LAN. The repository includes deployment source and public hashes. Keep runtime secrets and recovery directories outside the checkout.
