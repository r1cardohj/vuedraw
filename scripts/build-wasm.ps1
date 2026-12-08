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
  New-Item -ItemType Directory -Force web/wasm/bundles | Out-Null
  foreach ($app in 'counter', 'styles') {
    if (-not (Test-Path "examples/$app/dist/desktop/app.js")) {
      npm run build --workspace "@vuedraw/$app" -- --split
    }
    Copy-Item "examples/$app/dist/desktop/app.js" "web/wasm/bundles/$app.js" -Force
  }
  npx vite build --config web/demos/vite.config.ts
  Write-Output 'ready; serve with: npx http-server web/wasm -p 8791 -c-1'
  Write-Output 'gallery: http://localhost:8791/gallery.html ; single app: /?app=counter or ?app=styles'
} finally {
  Pop-Location
}
