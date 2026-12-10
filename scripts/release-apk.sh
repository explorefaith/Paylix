#!/usr/bin/env bash
# Copy the signed release APK into the web public dir so /download/paylix.apk
# serves it. The APK is gitignored (64MB binary) — run this after every
# `flutter build apk --release` before deploying the website.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SRC="$ROOT/apps/mobile/build/app/outputs/flutter-apk/app-release.apk"
DST="$ROOT/apps/web/public/download/paylix.apk"
if [ ! -f "$SRC" ]; then
  echo "error: $SRC not found — build first: flutter build apk --release" >&2
  exit 1
fi
mkdir -p "$(dirname "$DST")"
cp "$SRC" "$DST"
echo "copied: $DST ($(du -h "$DST" | cut -f1), sha256 $(sha256sum "$DST" | cut -c1-16)...)"
