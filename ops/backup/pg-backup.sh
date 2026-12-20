#!/bin/sh
# Logical backups with pg_dump (custom format: compressed, restorable per table).
# Runs forever: one backup every BACKUP_INTERVAL_SECONDS, files older than
# BACKUP_RETENTION_DAYS are removed. Connection comes from PGHOST/PGUSER/
# PGPASSWORD/PGDATABASE. Copy the files off this machine (S3, another host):
# a backup on the same disk as the database is not a backup.
set -eu

: "${BACKUP_DIR:=/backups}"
: "${BACKUP_RETENTION_DAYS:=7}"
: "${BACKUP_INTERVAL_SECONDS:=86400}"

mkdir -p "$BACKUP_DIR"

while true; do
  stamp=$(date -u +%Y%m%dT%H%M%SZ)
  target="$BACKUP_DIR/${PGDATABASE}-${stamp}.dump"
  # Write to a temp name first so a crash never leaves a truncated "good" file.
  if pg_dump --format=custom --no-owner --file="$target.partial"; then
    mv "$target.partial" "$target"
    echo "backup ok: $target ($(du -h "$target" | cut -f1))"
  else
    rm -f "$target.partial"
    echo "backup FAILED at $stamp" >&2
  fi
  find "$BACKUP_DIR" -name "${PGDATABASE}-*.dump" -type f -mtime "+$BACKUP_RETENTION_DAYS" -print -delete
  sleep "$BACKUP_INTERVAL_SECONDS"
done
