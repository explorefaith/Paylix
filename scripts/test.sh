#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

if ! command -v go >/dev/null 2>&1; then
  echo "Go is required for server checks." >&2
  exit 1
fi
if ! command -v npm >/dev/null 2>&1; then
  echo "npm is required for web checks." >&2
  exit 1
fi

cd server
unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
  echo "Go files need formatting:" >&2
  echo "$unformatted" >&2
  exit 1
fi
go vet ./...
go test ./...
if [ -n "${PAYLIX_TEST_DATABASE_URL:-}" ]; then
  go test ./internal/store -run 'TestConcurrentClaims|TestCleanupDeletesExpiredMessages' -v
else
  echo "Skipped PostgreSQL integration test: PAYLIX_TEST_DATABASE_URL is not set."
fi

cd ../apps/web
npm run lint
npm run build

cd ../mobile
if [ -x "$HOME/Android/jdk/21/bin/java" ]; then
  export JAVA_HOME="$HOME/Android/jdk/21"
  export ANDROID_HOME="${ANDROID_HOME:-$HOME/Android/Sdk}"
  export ANDROID_SDK_ROOT="$ANDROID_HOME"
  if [ ! -f android/local.properties ] || ! grep -q "^sdk.dir=" android/local.properties; then
    echo "sdk.dir=$ANDROID_HOME" > android/local.properties
  fi
  (cd android && ./gradlew :app:assembleDebug)
  (cd rust && cargo test)
else
  echo "Skipped Android build checks: Java 21 is not installed."
fi
