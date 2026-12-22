#!/bin/sh
# Logical backups with pg_dump (custom format: compressed, restorable per table).
# Runs forever: one backup every BACKUP_INTERVAL_SECONDS, files older than
# BACKUP_RETENTION_DAYS are removed. Connection comes from PGHOST/PGUSER/
# PGPASSWORD/PGDATABASE. `pg-backup.sh once` makes one backup and exits (non-zero
# when it fails). Copy the files off this machine (S3, another host):
# a backup on the same disk as the database is not a backup.
set -eu

: "${BACKUP_DIR:=/backups}"
: "${BACKUP_RETENTION_DAYS:=7}"
: "${BACKUP_INTERVAL_SECONDS:=86400}"

mkdir -p "$BACKUP_DIR"

backup() {
  stamp=$(date -u +%Y%m%dT%H%M%SZ)
  target="$BACKUP_DIR/${PGDATABASE}-${stamp}.dump"
  # Write to a temp name first so a crash never leaves a truncated "good" file.
  if ! pg_dump --format=custom --no-owner --file="$target.partial"; then
    rm -f "$target.partial"
    echo "backup FAILED at $stamp" >&2
    return 1
  fi
  mv "$target.partial" "$target"
  echo "backup ok: $target ($(du -h "$target" | cut -f1))"
  # Only after a good backup: while backups fail, the old ones are all you have.
  find "$BACKUP_DIR" -name "${PGDATABASE}-*.dump" -type f -mtime "+$BACKUP_RETENTION_DAYS" -print -delete
}

if [ "${1:-}" = once ]; then
  backup
  exit
fi

while true; do
  backup || true
  sleep "$BACKUP_INTERVAL_SECONDS"
done
