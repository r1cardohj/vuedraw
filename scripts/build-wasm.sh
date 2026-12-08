#!/usr/bin/env bash
# POSIX companion to scripts/build-wasm.ps1
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"
export PATH="$root/node_modules/.bin:$PATH"

export GOOS=js
export GOARCH=wasm
go build -o web/wasm/vuedraw.wasm ./cmd/vuedraw-wasm
unset GOOS GOARCH

# Go ships wasm_exec.js mode 0444; remove first so re-runs can overwrite.
rm -f web/wasm/wasm_exec.js
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/wasm/
chmod u+w web/wasm/wasm_exec.js
mkdir -p web/wasm/bundles

for app in counter styles; do
  if [[ ! -f "examples/$app/dist/desktop/app.js" ]]; then
    # Prefer npm exec so the hoisted @vuedraw/cli bin is found on CI.
    npm exec -w "@vuedraw/$app" -- vuedraw build --split
  fi
  cp "examples/$app/dist/desktop/app.js" "web/wasm/bundles/$app.js"
done

npx vite build --config web/demos/vite.config.ts
echo "ready; serve with: npx http-server web/wasm -p 8791 -c-1"
echo "gallery: http://localhost:8791/gallery.html ; embed: /embed.html?demo=button"
