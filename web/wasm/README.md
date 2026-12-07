# VueDraw WASM spike

The desktop host stack (goja + `internal/ui` + `internal/host`) compiled to
`js/wasm`, with a Canvas2D presenter. Bundles run in the same per-app goja
runtime as on desktop; pointer and wheel events go through the Go
`internal/ui` engine, so hit testing, scrolling, and component behavior match
the desktop.

## Run

```powershell
powershell -ExecutionPolicy Bypass -File scripts/build-wasm.ps1
npx http-server web/wasm -p 8791 -c-1
# http://localhost:8791/?app=counter
# http://localhost:8791/?app=styles   (Style Lab component gallery)
```

`vuedraw.wasm`, `wasm_exec.js`, and `bundles/` are build artifacts. Drop any
other application's split-build bundle into `bundles/<name>.js` and open
`?app=<name>` to try it. The canvas follows the browser viewport.

## How it works

- `internal/host/window_js.go` binds the application to the page canvas:
  DOM pointer/wheel events, `requestAnimationFrame` for frames and
  animations, `setTimeout` for JS timers, and a `resize` listener.
- `internal/text/engine_js.go` measures text through the page:
  `vuedrawMeasureRuns` walks rune prefixes with canvas `measureText`, so
  advances keep kerning. Line breaking is a greedy word/CJK break.
- `web/wasm/main.js` presents the display list with Canvas2D: rounded rects,
  borders, clips, shadows, and `fillText` for whole strings.

## Spike limitations

- Canvas and image commands are not drawn yet (Style Lab's drag/bounce cards
  stay blank), and text spans with mixed styles render in the base style.
- Keyboard and IME input, clipboard, native dialogs/menus/tray/multi-window
  are not wired up; window operations report unavailable.
- No devicePixelRatio scaling yet.
- Headless Chrome's `Page.captureScreenshot` can lag the canvas; use
  `canvas.toDataURL()` when verifying pixels.
