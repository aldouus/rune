#!/usr/bin/env bash
# Build the arm64 Go counter and package it with RuneActivity.
set -euo pipefail
cd "$(dirname "$0")/.."
export ANDROID_HOME="${ANDROID_HOME:-${ANDROID_SDK_ROOT:-}}"
: "${ANDROID_HOME:?Set ANDROID_HOME to the Android SDK directory.}"
ndk="${ANDROID_NDK_LATEST_HOME:-${ANDROID_NDK_HOME:-$(ls -d "$ANDROID_HOME"/ndk/* | sort -V | tail -1)}}"
toolchains=("$ndk"/toolchains/llvm/prebuilt/*/bin)
target=aarch64-linux-android
out="$PWD/target/go-android"
profile="${RUNE_GO_PROFILE:-rune-hot}"
cargo build -p rune-go --target "$target" --profile "$profile" --target-dir "$out"
(
  cd go
  export GOOS=android GOARCH=arm64 CGO_ENABLED=1
  export CC="${toolchains[0]}/aarch64-linux-android26-clang"
  export CGO_LDFLAGS="-L$out/$target/$profile -Wl,-z,max-page-size=16384"
  # Go's build cache does not track changes to an external static library.
  go build -a -buildmode=c-shared -o "$out/librune_counter.so" ./example
)
bash scripts/android-run.sh --build-only --abi arm64-v8a --native-lib "$out/librune_counter.so" go/example
