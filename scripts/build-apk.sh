#!/usr/bin/env bash
# Full SwipPay mobile build: Rust core first, then the native
# Kotlin/Compose app packages it into APKs with Gradle.
#
# Usage: scripts/build-apk.sh [split|universal]
#   split     -> separate APK per ABI (smaller downloads, recommended)
#   universal -> one APK with all ABIs (default for the website download)
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MOBILE="$ROOT/apps/mobile"

export JAVA_HOME="${JAVA_HOME:-$HOME/Android/jdk/21}"
export PATH="$HOME/.cargo/bin:$JAVA_HOME/bin:$PATH"
export ANDROID_HOME="${ANDROID_HOME:-$HOME/Android/Sdk}"
export ANDROID_SDK_ROOT="$ANDROID_HOME"

if [ ! -x "$JAVA_HOME/bin/java" ]; then
  echo "error: Java 21 not found at $JAVA_HOME. Set JAVA_HOME." >&2
  exit 1
fi
if [ ! -d "$ANDROID_HOME/platforms/android-35" ]; then
  echo "error: Android platform 35 not found under $ANDROID_HOME/platforms" >&2
  exit 1
fi

# local.properties is gitignored; make sure the SDK path is there for Gradle.
if [ ! -f "$MOBILE/android/local.properties" ] || ! grep -q "^sdk.dir=" "$MOBILE/android/local.properties"; then
  echo "sdk.dir=$ANDROID_HOME" > "$MOBILE/android/local.properties"
fi

echo "== 1/2 Rust core (parser, signing, upload)"
bash "$MOBILE/scripts/build-rust-android.sh"

echo "== 2/2 Gradle APK build"
cd "$MOBILE/android"
if [ "${1:-}" = "split" ]; then
  ./gradlew :app:assembleRelease \
    -Pandroid.injected.build.abi=arm64-v8a \
    -Pandroid.injected.build.abi=armeabi-v7a \
    -Pandroid.injected.build.abi=x86_64 || true
  # Split APKs need one ABI at a time; do it simply per ABI:
  for abi in arm64-v8a armeabi-v7a x86_64; do
    ./gradlew :app:assembleRelease -Pandroid.injected.build.abi=$abi
    cp "app/build/outputs/apk/release/app-release.apk" "app/build/outputs/apk/release/app-$abi-release.apk" 2>/dev/null || true
  done
else
  ./gradlew :app:assembleRelease
fi

echo "== 3/3 Verify the release signature"
# Every release APK produced here is checked before it is called done: a build
# signed by the wrong key cannot be updated over an installed app, and nothing
# in a directory listing shows that.
for apk in "$MOBILE"/android/app/build/outputs/apk/release/*-release.apk; do
  [ -f "$apk" ] || continue
  bash "$ROOT/scripts/verify-apk-signature.sh" "$apk"
done

echo "Done. APKs in: $MOBILE/android/app/build/outputs/apk/release/"
ls -lh "$MOBILE"/android/app/build/outputs/apk/release/*.apk 2>/dev/null || true
