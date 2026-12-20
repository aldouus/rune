#!/usr/bin/env bash
# Build separate Rust and Go modules. Serve target/go-web/site over HTTP.
set -euo pipefail
cd "$(dirname "$0")/.."
out="$PWD/target/go-web"
site="$out/site"
profile="${RUNE_GO_PROFILE:-rune-hot}"
mkdir -p "$out"
stage="$(mktemp -d "$out/build.XXXXXXXX")"
cleanup() {
  if [ -d "$stage/previous" ] && [ ! -e "$site" ]; then
    mv "$stage/previous" "$site"
  fi
  rm -rf "$stage"
}
trap cleanup EXIT
mkdir "$stage/site"
cd go
case "${1:-tinygo}" in
  tinygo)
    tinygo build -target wasm -o "$stage/site/app.wasm" ./example
    cp "$(tinygo env TINYGOROOT)/targets/wasm_exec.js" "$stage/site"
    ;;
  go)
    GOOS=js GOARCH=wasm go build -o "$stage/site/app.wasm" ./example
    goroot="$(go env GOROOT)"
    shim="$goroot/lib/wasm/wasm_exec.js"
    if [ ! -f "$shim" ]; then shim="$goroot/misc/wasm/wasm_exec.js"; fi
    cp "$shim" "$stage/site"
    ;;
  *) echo 'Select tinygo or go.' >&2; exit 2 ;;
esac
cd ..
cargo rustc -p rune-go --target wasm32-unknown-unknown --crate-type cdylib \
  --profile "$profile" --target-dir "$out"
wasm-bindgen "$out/wasm32-unknown-unknown/$profile/rune_go.wasm" --target web --out-dir "$stage/site"
cp go/web/{bridge.mjs,index.html} "$stage/site"
# Rune fetches the full Inter faces when text exceeds the startup subset.
cp crates/rune-text-fonts/assets/web/Inter-{Regular,Medium,SemiBold}.ttf "$stage/site"
cp crates/rune-text-fonts/assets/{Inter,IBMPlexMono}-LICENSE.txt "$stage/site"
# Publish only after both modules and their matching JS bindings are complete.
if [ -d "$site" ]; then mv "$site" "$stage/previous"; fi
mv "$stage/site" "$site"
echo "$site"
