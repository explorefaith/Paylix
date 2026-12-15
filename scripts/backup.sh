#!/usr/bin/env bash
# Back up the SwipPay database to a timestamped custom-format dump.
#
# Reads DATABASE_URL from the environment. Writes into PAYLIX_BACKUP_DIR
# (default ./backups), keeps dumps for PAYLIX_BACKUP_KEEP_DAYS days (default 14),
# and checks the archive with pg_restore --list before reporting success.
#
#   DATABASE_URL='postgres://…' scripts/backup.sh
set -euo pipefail

: "${DATABASE_URL:?set DATABASE_URL to the PostgreSQL connection URL}"
backup_dir="${PAYLIX_BACKUP_DIR:-./backups}"
keep_days="${PAYLIX_BACKUP_KEEP_DAYS:-14}"

for tool in pg_dump pg_restore; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    echo "$tool is required but was not found in PATH" >&2
    exit 1
  fi
done
if ! [[ "$keep_days" =~ ^[0-9]+$ ]] || [ "$keep_days" -lt 1 ]; then
  echo "PAYLIX_BACKUP_KEEP_DAYS must be a positive whole number" >&2
  exit 1
fi

umask 077
mkdir -p "$backup_dir"
stamp="$(date -u +%Y%m%dT%H%M%SZ)"
file="$backup_dir/swippay-$stamp.dump"
partial="$file.partial"

# A partial file must never look like a finished backup, so the archive is
# written under a temporary name and renamed only after it passes its own check.
if ! pg_dump --format=custom --no-owner --no-privileges --dbname="$DATABASE_URL" --file="$partial"; then
  rm -f "$partial"
  echo "pg_dump failed; no backup was kept" >&2
  exit 1
fi
if ! pg_restore --list "$partial" >/dev/null; then
  rm -f "$partial"
  echo "the dump could not be read back by pg_restore; no backup was kept" >&2
  exit 1
fi
mv "$partial" "$file"

echo "backup written: $file ($(du -h "$file" | cut -f1))"
find "$backup_dir" -type f -name 'swippay-*.dump' -mtime +"$keep_days" -print -delete
