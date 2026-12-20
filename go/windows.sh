#!/usr/bin/env bash
# Build the Windows example or its self-closing smoke test with MinGW.
set -euo pipefail
cd "$(dirname "$0")/.."
case "${1:-example}" in
  example) package=./example; exe=counter.exe ;;
  smoke) package=./smoke; exe=smoke.exe ;;
  *) echo 'Select example or smoke.' >&2; exit 2 ;;
esac
out="$PWD/target/go-win"
target=x86_64-pc-windows-gnu
profile="${RUNE_GO_PROFILE:-rune-hot}"
cargo build -p rune-go --target "$target" --profile "$profile" --target-dir "$out"
lib="$out/$target/$profile"
if [ "$(go env GOHOSTOS)" = windows ]; then
  lib="$(cygpath -m "$lib")"
  export CC="${CC:-gcc}"
else
  export CC="${CC:-x86_64-w64-mingw32-gcc}"
fi
cd go
export GOOS=windows GOARCH=amd64 CGO_ENABLED=1
# MinGW can default to 1 MiB. DX12 initialization in an unoptimized
# engine exceeds that stack. Reserve virtual space and commit it on demand.
export CGO_LDFLAGS="\"-L$lib\" -Wl,--stack,16777216"
go build -a -tags rune_custom -o "$out/$exe" "$package"
echo "$out/$exe"
