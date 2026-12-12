#!/usr/bin/env bash
# Full Paylix mobile build: Rust core first (85% of the work),
# then Flutter UI (15%) packages it into APKs.
#
# Usage: scripts/build-apk.sh [split|universal]
#   split     -> separate APK per ABI (smaller downloads, recommended)
#   universal -> one APK with all ABIs (default for the website download)
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MOBILE="$ROOT/apps/mobile"

FLUTTER="${FLUTTER:-$HOME/.cache/paylix-flutter/flutter/bin/flutter}"
export JAVA_HOME="${JAVA_HOME:-$HOME/Android/jdk/21}"
export PATH="$HOME/.cargo/bin:$JAVA_HOME/bin:$PATH"
export ANDROID_HOME="${ANDROID_HOME:-$HOME/Android/Sdk}"
export ANDROID_SDK_ROOT="$ANDROID_HOME"

echo "== 1/3 Rust core (parser, signing, upload)"
bash "$MOBILE/scripts/build-rust-android.sh"

echo "== 2/3 Flutter dependencies"
(cd "$MOBILE" && "$FLUTTER" pub get)

echo "== 3/3 Flutter APK build"
cd "$MOBILE"
if [ "${1:-}" = "split" ]; then
  "$FLUTTER" build apk --release --split-per-abi --target-platform=android-arm,android-arm64,android-x64
else
  "$FLUTTER" build apk --release
fi

echo "Done. APKs in: $MOBILE/build/app/outputs/flutter-apk/"
ls -lh "$MOBILE"/build/app/outputs/flutter-apk/app-*-release.apk 2>/dev/null || true
