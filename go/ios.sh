#!/usr/bin/env bash
# Link the Swift host, Go app archive and Rust engine for Apple Silicon.
set -euo pipefail
cd "$(dirname "$0")/.."
case "${1:-sim}" in
  sim) sdk=iphonesimulator; target=aarch64-apple-ios-sim; arch=arm64-apple-ios15.0-simulator ;;
  device) sdk=iphoneos; target=aarch64-apple-ios; arch=arm64-apple-ios15.0 ;;
  *) echo 'Select sim or device.' >&2; exit 2 ;;
esac
out="$PWD/target/go-ios"
profile="${RUNE_GO_PROFILE:-rune-hot}"
dir="$out/$target"
app="$dir/Counter.app"
sdk_path="$(xcrun --sdk "$sdk" --show-sdk-path)"
export IPHONEOS_DEPLOYMENT_TARGET=15.0
cargo build -p rune-go --target "$target" --profile "$profile" --target-dir "$out"
mkdir -p "$app" "$dir/include"
(
  cd go
  export GOOS=ios GOARCH=arm64 CGO_ENABLED=1
  export CC="$(xcrun --sdk "$sdk" -f clang)"
  export CGO_CFLAGS="-isysroot \"$sdk_path\" -target $arch"
  export CGO_LDFLAGS="$CGO_CFLAGS"
  go build -buildmode=c-archive -o "$dir/counter.a" ./example
)
cp go/example/ios/Info.plist "$app"
cp go/example/ios/module.modulemap ios/RuneView/Sources/CRuneView/include/RuneView.h "$dir/include"
xcrun --sdk "$sdk" swiftc -sdk "$sdk_path" -target "$arch" -parse-as-library \
  -I "$dir/include" -import-objc-header "$dir/counter.h" \
  ios/RuneView/Sources/RuneView/*.swift go/example/ios/Counter.swift \
  "$dir/counter.a" "$dir/$profile/librune_go.a" \
  -framework UIKit -framework UniformTypeIdentifiers -framework PhotosUI -framework LocalAuthentication \
  -framework QuartzCore -framework CoreFoundation -framework Security \
  -framework CoreGraphics -framework Network -framework AudioToolbox \
  -framework AVFoundation -framework CoreMedia -framework CoreText \
  -framework CoreVideo -framework IOSurface -framework Metal -liconv \
  -o "$app/Counter"
if [ "$sdk" = iphonesimulator ]; then codesign -s - --force "$app"; fi
echo "$app"
