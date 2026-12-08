#!/usr/bin/env bash
# Copy built wasm host + demo bundles into the VuePress public dir.
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

src=web/wasm
dest=docs/.vuepress/public/wasm

if [[ ! -f "$src/vuedraw.wasm" || ! -f "$src/wasm_exec.js" || ! -f "$src/bundles/demos.js" ]]; then
  echo "WASM assets missing — building wasm + demos (docs minimum)"
  # Docs only need the host + demos.js; avoid full app desktop builds here.
  if ! (
    set -euo pipefail
    export PATH="$root/node_modules/.bin:$PATH"
    export GOOS=js GOARCH=wasm
    go build -o web/wasm/vuedraw.wasm ./cmd/vuedraw-wasm
    unset GOOS GOARCH
    rm -f web/wasm/wasm_exec.js
    cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/wasm/
    chmod u+w web/wasm/wasm_exec.js
    mkdir -p web/wasm/bundles
    npx vite build --config web/demos/vite.config.ts
  ); then
    echo "warn: wasm build failed; VuePress will build without live demos" >&2
    exit 0
  fi
fi

if [[ ! -f "$src/vuedraw.wasm" || ! -f "$src/bundles/demos.js" ]]; then
  echo "warn: wasm artifacts still missing; skipping copy" >&2
  exit 0
fi

mkdir -p "$dest/bundles"
cp -f "$src/vuedraw.wasm" "$src/wasm_exec.js" "$src/presenter.js" "$src/canvas-replay.js" "$src/embed.html" "$dest/"
# optional helpers used by embed / gallery
[[ -f "$src/main.js" ]] && cp -f "$src/main.js" "$dest/"
[[ -f "$src/gallery.js" ]] && cp -f "$src/gallery.js" "$dest/"
[[ -f "$src/gallery.html" ]] && cp -f "$src/gallery.html" "$dest/"
[[ -f "$src/index.html" ]] && cp -f "$src/index.html" "$dest/"
cp -f "$src/bundles/"*.js "$dest/bundles/"
echo "docs wasm assets ready at $dest"
