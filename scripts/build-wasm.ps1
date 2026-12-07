$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Push-Location $root
try {
  $env:GOOS = 'js'
  $env:GOARCH = 'wasm'
  go build -o web/wasm/vuedraw.wasm ./cmd/vuedraw-wasm
  Remove-Item Env:GOOS
  Remove-Item Env:GOARCH
  Copy-Item "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/wasm/ -Force
  if (-not (Test-Path apps/counter/dist/desktop/app.js)) {
    npm run build --workspace @vuedraw/counter -- --split
  }
  Copy-Item apps/counter/dist/desktop/app.js web/wasm/app.js -Force
  Write-Output 'ready; serve with: npx http-server web/wasm -p 8791 -c-1'
} finally {
  Pop-Location
}
