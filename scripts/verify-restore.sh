#!/bin/sh
set -eu

backup="${1:?usage: verify-restore.sh BACKUP.db}"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
cp -- "$backup" "$tmp/restore.db"
repo="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
(cd "$repo/backend" && go run . verify-db "$tmp/restore.db")
(cd "$repo/backend" && go test ./...)
printf '%s\n' "restore verification passed for $backup"
