#!/usr/bin/env bash
# Build the Rust core for all Android ABIs and copy the .so files into
# android/app/src/main/jniLibs/<abi>/ so Gradle packages them in the APK.
# Rust does the heavy work: SMS parsing, HMAC signing, API upload.
# Kotlin/Compose draws the screen.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
RUST_DIR="$ROOT/rust"
JNI_DIR="$ROOT/android/app/src/main/jniLibs"

export CARGO_HOME="${CARGO_HOME:-$HOME/.cargo}"
export PATH="$CARGO_HOME/bin:$PATH"

if ! command -v cargo >/dev/null 2>&1; then
  echo "error: cargo not found. Install Rust: https://rustup.rs" >&2
  exit 1
fi

# Android NDK clang is needed as the linker for Android targets.
NDK="${ANDROID_NDK_HOME:-${ANDROID_NDK_ROOT:-$HOME/Android/Sdk/ndk/27.2.12479018}}"
if [ ! -d "$NDK" ]; then
  NDK="$(ls -d "$HOME"/Android/Sdk/ndk/* 2>/dev/null | sort -V | tail -1 || true)"
fi
if [ -z "${NDK:-}" ] || [ ! -d "$NDK" ]; then
  echo "error: Android NDK not found under ~/Android/Sdk/ndk" >&2
  exit 1
fi
TOOLCHAIN="$NDK/toolchains/llvm/prebuilt/linux-x86_64/bin"
export PATH="$TOOLCHAIN:$PATH"

declare -A TARGETS=(
  [aarch64-linux-android]=arm64-v8a
  [armv7-linux-androideabi]=armeabi-v7a
  [i686-linux-android]=x86
  [x86_64-linux-android]=x86_64
)
declare -A CLANGS=(
  [aarch64-linux-android]=aarch64-linux-android21-clang
  [armv7-linux-androideabi]=armv7a-linux-androideabi21-clang
  [i686-linux-android]=i686-linux-android21-clang
  [x86_64-linux-android]=x86_64-linux-android21-clang
)

for target in "${!TARGETS[@]}"; do
  abi="${TARGETS[$target]}"
  clang="${CLANGS[$target]}"
  echo "== rust: $target -> $abi"
  rustup target add "$target" >/dev/null 2>&1 || true
  env_key="$(echo "$target" | tr 'a-z-' 'A-Z_')"
  env "CARGO_TARGET_${env_key}_LINKER=$TOOLCHAIN/$clang" "CARGO_TARGET_${env_key}_AR=$TOOLCHAIN/llvm-ar" \
    cargo build --release --manifest-path "$RUST_DIR/Cargo.toml" --target "$target"
  src="$RUST_DIR/target/$target/release/libpaylix_core.so"
  dst="$JNI_DIR/$abi/libpaylix_core.so"
  mkdir -p "$(dirname "$dst")"
  cp "$src" "$dst"
  echo "   copied: $dst ($(du -h "$dst" | cut -f1))"
done

echo "Rust core ready in $JNI_DIR"
