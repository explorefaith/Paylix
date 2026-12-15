#!/usr/bin/env bash
# Refuse to publish an APK that is not signed by the real release key.
#
# A release build with the debug key looks fine until someone tries to install an
# update: Android only accepts an APK signed by the same key as the installed one,
# so a debug-signed "release" can never be upgraded and cannot go to a store. That
# mistake is invisible in a file listing, which is why this check exists.
#
# Usage: scripts/verify-apk-signature.sh <apk> [expected-sha256]
#   With no fingerprint argument, the expected one is read from
#   PAYLIX_RELEASE_CERT_SHA256 or from key.properties (expectedCertSha256).
#
# Exit codes: 0 signed by the expected key, 1 anything else.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
export JAVA_HOME="${JAVA_HOME:-$HOME/Android/jdk/21}"
export ANDROID_HOME="${ANDROID_HOME:-$HOME/Android/Sdk}"
# apksigner's launcher execs `java` by name, so JAVA_HOME alone is not enough.
export PATH="$JAVA_HOME/bin:$PATH"

APK="${1:-}"
if [ -z "$APK" ] || [ ! -f "$APK" ]; then
  echo "usage: scripts/verify-apk-signature.sh <apk> [expected-sha256]" >&2
  exit 1
fi

# apksigner ships with the build-tools; pick the newest one available.
APKSIGNER="$(find "$ANDROID_HOME/build-tools" -name apksigner -type f 2>/dev/null | sort -V | tail -1 || true)"
if [ -z "$APKSIGNER" ]; then
  echo "error: apksigner not found under $ANDROID_HOME/build-tools" >&2
  exit 1
fi

EXPECTED="${2:-${PAYLIX_RELEASE_CERT_SHA256:-}}"
if [ -z "$EXPECTED" ] && [ -f "$ROOT/apps/mobile/android/key.properties" ]; then
  EXPECTED="$(grep -E '^expectedCertSha256=' "$ROOT/apps/mobile/android/key.properties" | cut -d= -f2- || true)"
fi

echo "== apksigner verify $(basename "$APK")"
if ! "$APKSIGNER" verify --verbose "$APK"; then
  echo "error: apksigner rejected $APK" >&2
  exit 1
fi

# The signer certificate, lowercase hex, no colons — the same form apksigner
# prints and the same form keytool gives with -J-Duser.language=en.
ACTUAL="$("$APKSIGNER" verify --print-certs "$APK" \
  | grep -E '^Signer #1 certificate SHA-256 digest:' \
  | head -1 | sed -E 's/.*digest: *//' | tr -d ':' | tr 'A-Z' 'a-z')"

if [ -z "$ACTUAL" ]; then
  echo "error: could not read the signer certificate from $APK" >&2
  exit 1
fi
echo "signer sha256: $ACTUAL"

if [ -z "$EXPECTED" ]; then
  echo "!! no expected fingerprint was supplied."
  echo "!! Compare the line above with your release certificate, then record it:"
  echo "!!   expectedCertSha256=$ACTUAL   (in apps/mobile/android/key.properties)"
  echo "!! Or pass it: scripts/verify-apk-signature.sh $APK $ACTUAL"
  exit 1
fi

EXPECTED="$(printf '%s' "$EXPECTED" | tr -d ':' | tr 'A-Z' 'a-z')"
if [ "$ACTUAL" != "$EXPECTED" ]; then
  echo "error: $APK is signed by the wrong key." >&2
  echo "  expected: $EXPECTED" >&2
  echo "  actual:   $ACTUAL" >&2
  echo "Do not publish this file." >&2
  exit 1
fi

echo "ok: signed by the expected release key"
