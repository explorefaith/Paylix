



set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SRC="$ROOT/apps/mobile/android/app/build/outputs/apk/release/app-release.apk"
DST="$ROOT/apps/web/public/download/swippay.apk"
if [ ! -f "$SRC" ]; then
  echo "error: no APK at $SRC — run scripts/build-apk.sh first" >&2
  exit 1
fi




bash "$ROOT/scripts/verify-apk-signature.sh" "$SRC"

mkdir -p "$(dirname "$DST")"
cp "$SRC" "$DST"
ls -lh "$DST"
