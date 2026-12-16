




















set -euo pipefail

PGHOME="${PGHOME:-$HOME/.local/opt/swippay-pg}"
PGDATA_DIR="${PGDATA_DIR:-$HOME/.local/share/swippay-pg/data}"
PGPORT="${PGPORT:-5433}"
PG_VERSION="${PG_VERSION:-16.4.0}"
PGUSER="${PGUSER:-swippay}"
PGDATABASE="${PGDATABASE:-swippay}"
PGLOG="${PGLOG:-$HOME/.local/share/swippay-pg/server.log}"

PGBIN="$PGHOME/bin"
ZONKY_BASE="https://repo1.maven.org/maven2/io/zonky/test/postgres/embedded-postgres-binaries-linux-amd64"
JAR="embedded-postgres-binaries-linux-amd64-$PG_VERSION.jar"






run_as() {
  local bin="$1"
  shift
  ( exec -a "$bin" "$bin" "$@" )
}

is_running() {
  if command -v ss >/dev/null 2>&1; then
    ss -ltn 2>/dev/null | grep -q "127.0.0.1:$PGPORT"
  else
    (exec 3<>"/dev/tcp/127.0.0.1/$PGPORT") >/dev/null 2>&1
  fi
}

fetch_binaries() {
  [ -x "$PGBIN/postgres" ] && return
  echo "Fetching PostgreSQL $PG_VERSION into $PGHOME ..."
  command -v curl >/dev/null 2>&1 || { echo "error: curl is required" >&2; exit 1; }
  command -v unzip >/dev/null 2>&1 || { echo "error: unzip is required" >&2; exit 1; }
  local work
  work="$(mktemp -d)"
  curl -fsSL --max-time 300 -o "$work/$JAR" "$ZONKY_BASE/$PG_VERSION/$JAR"
  (cd "$work" && unzip -o -q "$JAR" postgres-linux-x86_64.txz)
  mkdir -p "$PGHOME"
  tar -xJf "$work/postgres-linux-x86_64.txz" -C "$PGHOME"
  rm -rf "$work"
}

init_cluster() {
  [ -s "$PGDATA_DIR/PG_VERSION" ] && return
  echo "Initialising a cluster in $PGDATA_DIR ..."
  rm -rf "$PGDATA_DIR"
  mkdir -p "$PGDATA_DIR"
  run_as "$PGBIN/initdb" -D "$PGDATA_DIR" -U "$PGUSER" --auth=trust -E UTF8 \
    -L "$PGHOME/share/postgresql" >/dev/null
}

create_database() {
  
  
  
  if "$PGBIN/postgres" --single -D "$PGDATA_DIR" postgres >/dev/null 2>&1 <<SQL
CREATE DATABASE $PGDATABASE OWNER $PGUSER;
SQL
  then
    echo "Created database $PGDATABASE"
  fi
}

start() {
  fetch_binaries
  init_cluster
  if is_running; then
    echo "PostgreSQL already listening on 127.0.0.1:$PGPORT"
  else
    create_database
    mkdir -p "$(dirname "$PGLOG")"
    echo "Starting PostgreSQL on 127.0.0.1:$PGPORT (log: $PGLOG)"
    run_as "$PGBIN/postgres" -D "$PGDATA_DIR" -p "$PGPORT" -k "$PGDATA_DIR" \
      -c listen_addresses=127.0.0.1 >>"$PGLOG" 2>&1 &
  fi
  for _ in $(seq 1 40); do
    if is_running; then
      echo "ready: postgres://$PGUSER@127.0.0.1:$PGPORT/$PGDATABASE?sslmode=disable"
      return
    fi
    sleep 0.5
  done
  echo "error: PostgreSQL did not start; see $PGLOG" >&2
  tail -20 "$PGLOG" >&2 || true
  exit 1
}

stop() {
  if is_running; then
    run_as "$PGBIN/pg_ctl" -D "$PGDATA_DIR" -m fast stop
  else
    echo "not running"
  fi
}

status() {
  if is_running; then
    echo "listening on 127.0.0.1:$PGPORT (data: $PGDATA_DIR)"
  else
    echo "not running (data: $PGDATA_DIR)"
  fi
}

case "${1:-start}" in
  start) start ;;
  stop) stop ;;
  status) status ;;
  *)
    echo "usage: $0 start|stop|status" >&2
    exit 2
    ;;
esac
