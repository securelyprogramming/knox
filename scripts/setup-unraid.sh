#!/bin/sh
# Start an already provisioned deployment. Initial provisioning is in SETUP.md.
set -eu
repo=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repo/deploy/unraid"
for file in ca.crt server.crt server.key encryption.key postgres-password; do
  if [ ! -s "/mnt/user/appdata/knox/secrets/$file" ]; then
    echo "Missing runtime file $file. Follow initial provisioning in SETUP.md." >&2
    exit 1
  fi
done
if [ ! -s /mnt/user/appdata/knox/public/ca.crt ]; then
  echo 'Missing public CA. Follow initial provisioning in SETUP.md.' >&2
  exit 1
fi
docker compose config --quiet
docker compose build
docker compose up -d --wait
docker compose ps
