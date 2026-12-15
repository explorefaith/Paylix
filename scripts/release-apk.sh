#!/usr/bin/env bash
# Copy the signed release APK into the web public dir so /download/swippay.apk
# serves it. The APK is gitignored (large binary) — run this after every
# Gradle release build before deploying the website.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SRC="$ROOT/apps/mobile/android/app/build/outputs/apk/release/app-release.apk"
DST="$ROOT/apps/web/public/download/swippay.apk"
if [ ! -f "$SRC" ]; then
  echo "error: no APK at $SRC — run scripts/build-apk.sh first" >&2
  exit 1
fi

# This file is about to become the download on the public website, so it is
# checked here even though the build already checked it: the point of this copy
# is publication, and a wrongly signed APK must not reach it.
bash "$ROOT/scripts/verify-apk-signature.sh" "$SRC"

mkdir -p "$(dirname "$DST")"
cp "$SRC" "$DST"
ls -lh "$DST"
