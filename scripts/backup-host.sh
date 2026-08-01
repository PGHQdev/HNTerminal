#!/bin/sh
set -eu

BACKUP_DIR="${HNMAX_BACKUP_DIR:-./backups}"
COMPOSE="${COMPOSE_FILE:-docker-compose.yml}"

mkdir -p "$BACKUP_DIR"
"$(dirname "$0")/check-disk-space.sh" "$BACKUP_DIR"
stamp="$(date -u +%Y%m%dT%H%M%SZ)"
destination="$BACKUP_DIR/hnmax-$stamp.db"
if ! docker compose -f "$COMPOSE" exec -T backend /hnmax backup "/backups/$(basename "$destination")"; then
  printf '%s\n' "backup failed" >&2
  exit 1
fi
find "$BACKUP_DIR" -type f -name 'hnmax-*.db' -mtime +14 -delete
test -s "$destination"
