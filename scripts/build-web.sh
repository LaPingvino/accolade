#!/bin/sh
# SPDX-License-Identifier: MIT OR GPL-3.0-or-later
# Builds Accolade's site into dist/web (or $1): the landing page in site/
# at the root, the web version (WebAssembly, Go's wasm_exec.js, the page
# in web/) under web/, the help pages in help/, the Fountain cheat sheet in fountain/
# and the screenshots the
# landing page shows. Serve the folder over http(s).
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
out=${1:-$root/dist/web}
mkdir -p "$out/web" "$out/screenshots"
version=$(git -C "$root" describe --tags --always)
GOOS=js GOARCH=wasm GOWORK=off go build -C "$root" -ldflags="-s -w -X main.version=$version" -o "$out/web/accolade.wasm" .
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/web/"
cp -r "$root"/web/. "$out/web/"
cp -r "$root"/site/. "$out/"
cp "$root"/screenshots/main.png "$root"/screenshots/structure.png "$root"/screenshots/script-ar.png "$out/screenshots/"
# the help as web pages, /help/<page>.html, and the Fountain cheat
# sheet's own page at /fountain/ (docs/help; pure Go, no cgo)
CGO_ENABLED=0 GOWORK=off go run -C "$root" ./docs/help/cmd/helpsite -version "$version" -fountain "$out/fountain" "$out/help"
echo "web version in $out ($(du -h "$out/web/accolade.wasm" | cut -f1) of WebAssembly)"
