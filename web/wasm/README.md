# VueDraw WASM documentation host

> **Experimental documentation and component-showcase support only.** This is
> not a general-purpose web backend. Do not use it for production web
> applications or assume feature parity with the desktop hosts.

The desktop host stack (moejs + `internal/ui` + `internal/host`) compiled to
`js/wasm`, with a Canvas2D presenter. Bundles run in the same per-app moejs
runtime as on desktop; pointer and wheel events go through the Go
`internal/ui` engine, so hit testing, scrolling, and component behavior match
the desktop.

## Run

```powershell
powershell -ExecutionPolicy Bypass -File scripts/build-wasm.ps1
npx http-server web/wasm -p 8791 -c-1
# http://localhost:8791/gallery.html  (per-component gallery, one JS+Vue
#                                      instance and canvas per component)
# http://localhost:8791/?app=counter
# http://localhost:8791/?app=styles   (Style Lab page)
```

`vuedraw.wasm`, `wasm_exec.js`, and `bundles/` are build artifacts. Drop any
other application's split-build bundle into `bundles/<name>.js` and open
`?app=<name>` to try it. Canvases size to their CSS box.

The gallery mounts `bundles/demos.js` (built from `web/demos/`) with
`__vuedrawDemo=<name>` prepended, one small component per canvas; instances
share the WASM module but nothing else, and mount lazily on scroll. Adding a
component means a `web/demos/components/<Name>Demo.vue`, an entry in
`components/index.ts`, and a line in `gallery.js`.

## How it works

- `internal/host/window_js.go` binds the application to the page canvas:
  DOM pointer/wheel events, `requestAnimationFrame` for frames and
  animations, `setTimeout` for JS timers, and a `resize` listener.
- `internal/text/engine_js.go` measures text through the page:
  `vuedrawMeasureRuns` walks rune prefixes with canvas `measureText`, so
  advances keep kerning. Line breaking is a greedy word/CJK break.
- `web/wasm/presenter.js` presents the display list with Canvas2D: rounded
  rects, borders, clips, shadows, `fillText`, layout `image` draws, and
  `canvas` recordings replayed via `canvas-replay.js` (path stroke/fill,
  rects, text, nested drawImage). The host keeps canvas payloads on js
  instead of rasterizing them into a Go image cache. The page backing
  store and each canvas offscreen layer are sized to
  `logical CSS size × devicePixelRatio`; op transforms are multiplied by
  DPR the same way desktop `rasterizeCanvas` uses `renderer.scale`, so
  layout stays in CSS pixels while Retina strokes (e.g. CheckBox) stay
  sharp.

## Spike limitations

- Text spans with mixed styles still render in the base style.
- `image.load` for relative filesystem paths still needs a fetch-backed
  bridge; absolute `http(s)` / `data:` sources work when the browser can
  fetch them for presenter `drawImage`.
- Keyboard and IME input, clipboard, contextmenu, native
  dialogs/menus/tray/multi-window are not wired up; window operations report
  unavailable. Input/TextArea/ContextMenu demos wait for those bridges;
  Markdown waits on richer text + native commands.
- Headless Chrome's `Page.captureScreenshot` can lag the canvas; use
  `canvas.toDataURL()` when verifying pixels.
