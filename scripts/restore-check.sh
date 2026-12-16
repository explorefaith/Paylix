










set -euo pipefail

backup_file="${1:-}"
if [ -z "$backup_file" ]; then
  echo "usage: scripts/restore-check.sh <backup.dump>" >&2
  exit 2
fi
if [ ! -f "$backup_file" ]; then
  echo "backup file not found: $backup_file" >&2
  exit 1
fi
: "${swippay_RESTORE_DATABASE_URL:?set swippay_RESTORE_DATABASE_URL to an empty scratch database}"
if [ -n "${DATABASE_URL:-}" ] && [ "$swippay_RESTORE_DATABASE_URL" = "$DATABASE_URL" ]; then
  echo "swippay_RESTORE_DATABASE_URL must not be the live DATABASE_URL" >&2
  exit 1
fi

for tool in pg_restore psql; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    echo "$tool is required but was not found in PATH" >&2
    exit 1
  fi
done

existing="$(psql "$swippay_RESTORE_DATABASE_URL" -At -v ON_ERROR_STOP=1 \
  -c "SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public'")"
if [ "$existing" != "0" ]; then
  echo "the scratch database already has $existing public table(s); use an empty database" >&2
  exit 1
fi

pg_restore --no-owner --no-privileges --exit-on-error \
  --dbname="$swippay_RESTORE_DATABASE_URL" "$backup_file"

tables="$(psql "$swippay_RESTORE_DATABASE_URL" -At -v ON_ERROR_STOP=1 \
  -c "SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public'")"
if ! [[ "$tables" =~ ^[0-9]+$ ]] || [ "$tables" -lt 1 ]; then
  echo "restore finished but no tables were found" >&2
  exit 1
fi

echo "restore ok: $tables tables"
psql "$swippay_RESTORE_DATABASE_URL" -At -v ON_ERROR_STOP=1 -F '=' -c "
  SELECT 'merchants', count(*) FROM merchants
  UNION ALL SELECT 'devices', count(*) FROM devices
  UNION ALL SELECT 'messages', count(*) FROM messages
  UNION ALL SELECT 'transactions', count(*) FROM transactions
  UNION ALL SELECT 'webhook_deliveries', count(*) FROM webhook_deliveries
  ORDER BY 1"
