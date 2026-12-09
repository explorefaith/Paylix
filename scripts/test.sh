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
if command -v flutter >/dev/null 2>&1; then
  if command -v dart >/dev/null 2>&1; then
    dart format --output=none --set-exit-if-changed lib
  fi
  flutter analyze
else
  echo "Skipped Flutter checks: flutter is not installed."
fi
