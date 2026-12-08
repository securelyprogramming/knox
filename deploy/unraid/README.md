# Knox on Unraid

This deployment runs Pinterest Knox with persistent PostgreSQL storage, AES-256-GCM encryption for stored secret values, and HTTPS at `https://192.168.1.176:9443`. The server intentionally grants administrator access without a Knox login to clients in `192.168.1.0/24`. Every permitted LAN client can read, change, or delete every secret. This configuration is for the explicitly selected trusted-LAN access model, not public hosting or isolation between projects.

The upstream Knox development server is not used. `cmd/knox-server` provides the persistent database connection, file-based encryption key, TLS server, request limits, network checks, and shared `lan-admin` principal. `cmd/knox` provides the native client with certificate verification. The upstream library is pinned to commit `4f3284e590fe9105c0ca258f9bb92fd7fd284f87`. The PostgreSQL image and Go build image are pinned by digest.

## Deployed locations

- Unraid containers: `knox`, `knox-db`, and `knox-ca`, registered in Compose Manager with autostart.
- Deployment source: `/mnt/user/appdata/knox/deploy`.
- PostgreSQL data: `/mnt/user/appdata/knox/postgres`.
- Runtime secret files: `/mnt/user/appdata/knox/secrets`, mounted read-only into Knox.
- Database backups: `/mnt/user/appdata/knox/backups`.
- Mac CLI: `~/.local/bin/knox`; client configuration: `~/.config/knox/config.json`.
- Private recovery material: `~/code/secrets_notes_scripts/knox-bootstrap`. Never publish or delete this directory.
- Secret catalog and operator instructions: `~/code/secrets_notes_scripts/knox/README.md` and `import-manifest.json`.

The server binds Docker's published port specifically to `192.168.1.176`. It also validates the actual peer IP against the configured CIDRs and does not trust forwarded IP headers. Requests carrying a foreign browser Origin are denied. PostgreSQL has no published port. Do not expose this service through a public reverse proxy, router port forwarding, or a public tunnel.

## Build and deploy

The Dockerfile runs the network-boundary tests before compiling the Linux server/client and Apple Silicon Mac client. The build context explicitly excludes everything except source and Go module files.

```sh
# On the Unraid host, after copying this deployment directory:
cd /mnt/user/appdata/knox/deploy
docker compose build
docker compose up -d
docker compose ps
```

Initial private material is generated once with `scripts/bootstrap.py`, using Python and `cryptography`. It refuses to overwrite an existing directory. Copy only `ca.crt`, `server.crt`, `server.key`, `encryption.key`, and `postgres-password` to the runtime secrets directory; keep `ca.key` off the server. The directory is owned by `root:10001` with mode 750; files use mode 640. The Knox container runs as user 10001 with a read-only filesystem and dropped capabilities. The PostgreSQL initialization process reads its password file directly; no passwords appear in Compose environment values.

The generated server certificate lasts one year. Renew its certificate using the private CA before it expires. Keep the existing database encryption key during TLS renewal. Replacing that encryption key without migrating the encrypted records makes the database unreadable.

## Client access

Open the LAN setup page at `http://192.168.1.176:9080/` for Windows, Ubuntu, and macOS installers. Verify the downloaded installer against the pinned hash in `AGENTS.md` before running it. The installer verifies the public CA and native binary, installs the client, and preserves existing configuration. Alternatively, copy the public `ca.crt` to a client through a trusted channel. It is a trust certificate, not a secret or a login credential. Configure the CLI with this JSON, substituting the client's absolute CA path:

```json
{
  "host": "192.168.1.176:9443",
  "ca": "/absolute/path/to/ca.crt"
}
```

Save it as `~/.config/knox/config.json`. No client certificate, Knox token, or SSH tunnel is needed. For a browser, trust the private CA in that device's trust store first. Knox is primarily an API and CLI; the root page is a small service status page, not a secret-management dashboard.

```sh
knox keys
curl --cacert ~/.config/knox/ca.crt https://192.168.1.176:9443/healthz
```

`knox get -n SECRET_ID` prints plaintext. Capture its output in an application, or use `scripts/knox_secret.py SECRET_ID --verify` to verify retrieval without displaying content. The Python helper imports `requests`; the existing tester setup virtual environment includes it. The helper can export to a new file with mode 600 using `--output`, and refuses to overwrite a file.

## Import and updates

`scripts/import_secrets.py` imports the authorized secrets folder records, individual `.env` values, signing material, existing private backups, decrypted setup records, and each project's tester CSV. Decryption and transfer happen in memory. Originals remain in place. Runtime environments, caches, generated Knox reports, and Knox's own bootstrap/recovery files are excluded. The import verifies byte-for-byte read-back, and refuses to replace an existing key with different content. Imported file snapshots do not automatically track future edits.

Keys use only letters, digits, underscores, and colons. Examples: `testers:twobowling_com`, `testing:smtp`, and `env:secrets_env:VARIABLE_NAME`. The import manifest maps every source to its actual secret ID. A working Knox secret does not mean a pending tester signup succeeded: inspect the CSV status column.

## Backup and recovery

On Unraid, run `scripts/backup.sh`. It creates a mode-600 PostgreSQL custom-format dump and checks that `pg_restore` can read its catalog. It does not install a backup schedule. Keep a separate secure backup of `encryption.key`, the database password, and TLS recovery material. Secret values are encrypted in the database, but key names, access rules, and version metadata are not.

To restore, stop the Knox service, restore the dump into a clean PostgreSQL database, mount the original encryption key and required runtime files, then restart Knox and verify a known secret. Never restore over a live database. The initial backup was also restored into a temporary isolated database and its record count checked before that temporary database was removed.

This is a single-host service. Docker restart policies and Compose Manager autostart are configured; a complete Unraid host reboot was not performed. There is no individual identity attribution in this shared LAN mode: audit records identify `lan-admin` and the network peer. Adding authentication later requires an explicit migration of the access policy.

## Public bootstrap service

`Dockerfile.ca` builds a minimal Go HTTP server plus six native client binaries. The installers embed the hashes of the exact binaries built with them. `bootstrap/SHA256SUMS.txt` records the deployed bundle's checksums, obtained through authenticated SSH; it must be refreshed along with the agent documentation when rebuilding changes the files.

The service listens on LAN port 9080 and accepts only the actual LAN or loopback peer. It serves an explicit allowlist of public files, with no directory listing, general filesystem access, write methods, or wildcard CORS. Its only bind mount is `/mnt/user/appdata/knox/public/ca.crt`; never mount the private runtime or recovery directory. It validates that this file is exactly the deployment's pinned public CA before listening. Bootstrap downloads use HTTP; clients establish trust using the independently pinned installer hash, then the installer-pinned certificate and binary hashes.

For this existing deployment, create the public directory and copy only the CA certificate there with mode 644. Build and start just the bootstrap service:

```sh
docker compose build ca
docker compose up -d --no-deps ca
```

Update both build contexts to absolute paths in Compose Manager's registered file. The Knox API and database do not need to restart for a bootstrap-only change. The setup scripts configure application-specific CA trust, not browser/system trust. They preserve an existing client config and report that it should be checked rather than overwriting it.

Verification: Go tests cover denied peers, forwarded-header spoofing, private/traversal paths, read-only methods, and non-certificate input. All served downloads were checked against the image's manifest obtained over SSH. macOS Apple Silicon and Ubuntu ARM64 installers completed and connected over verified HTTPS. Windows and the other architectures were cross-compiled, but were not executed on native devices.
