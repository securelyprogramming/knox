#!/bin/sh
set -eu
umask 077
cd /mnt/user/appdata/knox/deploy
backup_dir=/mnt/user/appdata/knox/backups
mkdir -p "$backup_dir"
backup_file="$backup_dir/knox-$(date -u +%Y%m%dT%H%M%SZ).dump"
set -C
# Encryption key and TLS recovery material must be backed up separately.
docker compose exec -T db pg_dump -U knox -d knox -Fc > "$backup_file"
docker compose exec -T db pg_restore --list < "$backup_file" >/dev/null
printf 'Verified database backup: %s\n' "$backup_file"
