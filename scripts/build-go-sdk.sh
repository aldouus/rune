#!/usr/bin/env bash
# Produce a self-contained engine and platform host for the Rune Go binding.
set -euo pipefail
cd "$(dirname "$0")/.."
export COPYFILE_DISABLE=1 LC_ALL=C TZ=UTC
out="$PWD/target/go-sdk"
mkdir -p "$out"
stage="$(mktemp -d "$out/.stage.XXXXXXXX")"
trap 'rm -rf "$stage"' EXIT

# Include the MIT notices for the registry crates linked into this target.
crate_notices() {
    cargo tree --locked --offline -p rune-go --target "$triple" ${features[@]+"${features[@]}"} \
        --prefix none --edges normal --format '{p}' | sort -u |
        while read -r name version source; do
            case "$source" in ""|"(proc-macro)") ;; *) continue ;; esac
            crate=("${CARGO_HOME:-$HOME/.cargo}/registry/src"/*/"$name-${version#v}")
            case "$name" in
                raw-window-handle) license=LICENSE-MIT.md ;;
                slab) license=LICENSE ;;
                *) license=LICENSE-MIT ;;
            esac
            printf '%s %s\n\n' "$name" "${version#v}"
            cat "${crate[0]}/$license"
            if [[ -f "${crate[0]}/LICENSE-UNICODE" ]]; then cat "${crate[0]}/LICENSE-UNICODE"; fi
            printf '\n\n'
        done
}

package_sdk() (
    target="$1"
    case "$target" in
        darwin-arm64|darwin-amd64|ios|android-arm64|linux-amd64|windows-amd64|js-wasm) ;;
        *) echo "Unsupported SDK target $target." >&2; exit 2 ;;
    esac
    dir="$stage/$target"
    build="$out/build/$target"
    mkdir -p "$dir/notices"
    cp LICENSE THIRD_PARTY_NOTICES.md "$dir/"
    cp crates/rune-a11y/THIRD_PARTY_NOTICES.md "$dir/notices/accessibility.txt"
    cp crates/rune-svg/LICENSE-BSD-3-CLAUSE "$dir/notices/svg.txt"
    cp crates/rune-text-fonts/assets/{Inter,IBMPlexMono}-LICENSE.txt "$dir/notices/"
    export RUSTFLAGS="--remap-path-prefix=$HOME=/build --remap-path-prefix=$PWD=/rune --remap-path-prefix=${TMPDIR:-/tmp/}=/tmp/"
    args=(--locked -p rune-go --target-dir "$build" --profile release-lean)
    features=(--no-default-features)
    case "$target" in
        darwin-arm64|darwin-amd64)
            triple=aarch64-apple-darwin
            if [[ $target == darwin-amd64 ]]; then triple=x86_64-apple-darwin; fi
            export MACOSX_DEPLOYMENT_TARGET=14.0
            features+=(--features rune/macos-standard-menus)
            ;;
        ios)
            triple=aarch64-apple-ios
            export IPHONEOS_DEPLOYMENT_TARGET=17.0
            mkdir -p "$stage/headers" "$dir/swift"
            cp go/example/ios/module.modulemap ios/RuneView/Sources/CRuneView/include/RuneView.h "$stage/headers/"
            cp ios/RuneView/Sources/RuneView/*.swift "$dir/swift/"
            cargo build "${args[@]}" "${features[@]}" --target "$triple" --target "$triple-sim"
            xcodebuild -create-xcframework \
                -library "$build/$triple/release-lean/librune_go.a" -headers "$stage/headers" \
                -library "$build/$triple-sim/release-lean/librune_go.a" -headers "$stage/headers" \
                -output "$dir/Rune.xcframework"
            ;;
        android-arm64)
            triple=aarch64-linux-android
            ndk="${ANDROID_NDK_HOME:?Set ANDROID_NDK_HOME to your Android NDK directory.}"
            tools=("$ndk"/toolchains/llvm/prebuilt/*/bin)
            export CC_aarch64_linux_android="${tools[0]}/aarch64-linux-android28-clang"
            export CXX_aarch64_linux_android="${tools[0]}/aarch64-linux-android28-clang++"
            export AR_aarch64_linux_android="${tools[0]}/llvm-ar"
            export CARGO_TARGET_AARCH64_LINUX_ANDROID_LINKER="$CC_aarch64_linux_android"
            export RUSTFLAGS="$RUSTFLAGS -C link-arg=-Wl,-z,max-page-size=16384"
            mkdir -p "$dir/kotlin"
            cp crates/rune/android/src/main/java/dev/rune/*.kt go/media/android/*.kt "$dir/kotlin/"
            cp crates/rune/android/proguard-rules.pro "$dir/"
            cp go/media/android/proguard-rules.pro "$dir/media-rules.pro"
            ;;
        linux-amd64) triple=x86_64-unknown-linux-gnu ;;
        windows-amd64) triple=x86_64-pc-windows-gnu ;;
        js-wasm)
            triple=wasm32-unknown-unknown
            features=()
            cargo rustc "${args[@]}" --target "$triple" --crate-type cdylib
            mkdir "$dir/web"
            wasm-bindgen "$build/$triple/release-lean/rune_go.wasm" --target web --out-dir "$dir/web"
            cp go/web/bridge.mjs go/web/index.html crates/rune-text-fonts/assets/web/Inter-{Regular,Medium,SemiBold}.ttf "$dir/web/"
            ;;
    esac
    if [[ $target != js-wasm && $target != ios ]]; then
        cargo build "${args[@]}" "${features[@]}" --target "$triple"
        cp "$build/$triple/release-lean/librune_go.a" "$dir/"
    fi
    crate_notices >"$dir/notices/crates.txt"
    cd "$dir"
    if grep -rlaF -e "$HOME/" -e "$OLDPWD/" -e "${TMPDIR:-/tmp/}" .; then
        echo "The SDK contains a local path." >&2
        exit 1
    fi
    # Normalize timestamps, file permissions and order before hashing the archive.
    find . -type f -exec chmod 644 {} + -exec touch -t 200001010000 {} +
    archive="rune-go-$target.zip"
    find . -type f | sort | zip -q -X "$stage/$archive" -@
    mv "$stage/$archive" "$out/$archive"
    cd "$out"
    shasum -a 256 "$archive"
)

if [[ $# == 0 ]]; then
    set -- darwin-arm64 darwin-amd64 ios android-arm64 js-wasm linux-amd64 windows-amd64
fi
for sdk in "$@"; do
    package_sdk "$sdk"
done
