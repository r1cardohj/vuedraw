# VueDraw WASM spike

The desktop host stack (goja + `internal/ui` + `internal/host`) compiled to
`js/wasm`, with a Canvas2D presenter. The Counter bundle runs in the same
per-app goja runtime as on desktop; pointer and wheel events go through the
Go `internal/ui` engine, so hit testing and scrolling match desktop behavior.

## Run

```powershell
powershell -ExecutionPolicy Bypass -File scripts/build-wasm.ps1
npx http-server web/wasm -p 8791 -c-1
# open http://localhost:8791
```

`vuedraw.wasm`, `wasm_exec.js`, and `app.js` are build artifacts. Replace
`app.js` with any other application's split-build bundle to try it.

## Spike limitations

- Text measurement uses the stub engine (half an em per rune), so labels can
  clip; drawing uses canvas `fillText`. The `internal/text` cluster engine
  (`clusters.go`, currently Android-only and unfinished) is the intended path.
- Canvas/image commands, keyboard and IME input, clipboard, and native
  dialogs/menus/tray/multi-window are not wired up.
- `window.open` and other window operations report unavailable.
