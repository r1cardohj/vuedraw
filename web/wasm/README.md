# VueDraw WASM documentation host

> **Experimental documentation and component-showcase support only.** This is
> not a general-purpose web backend. Do not use it for production web
> applications or assume feature parity with the desktop hosts.

The desktop host stack (goja + `internal/ui` + `internal/host`) compiled to
`js/wasm`, with a Canvas2D presenter. Bundles run in the same per-app goja
runtime as on desktop; pointer and wheel events go through the Go
`internal/ui` engine, so hit testing, scrolling, and component behavior match
the desktop.

## Run

```powershell
powershell -ExecutionPolicy Bypass -File scripts/build-wasm.ps1
npx http-server web/wasm -p 8791 -c-1
# http://localhost:8791/gallery.html  (per-component gallery, one goja+Vue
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
  rects, borders, clips, shadows, and `fillText` for whole strings. The
  backing store is sized to `CSS box × devicePixelRatio`; drawing uses a DPR
  transform so layout stays in CSS pixels while Retina screens stay sharp.

## Spike limitations

- Canvas and image commands are not drawn yet (Style Lab's drag/bounce cards
  stay blank), and text spans with mixed styles render in the base style.
- Keyboard and IME input, clipboard, contextmenu, native
  dialogs/menus/tray/multi-window are not wired up; window operations report
  unavailable. Input/TextArea/ContextMenu demos wait for those bridges;
  Canvas/Image/Markdown wait for canvas drawing and native commands.
- Headless Chrome's `Page.captureScreenshot` can lag the canvas; use
  `canvas.toDataURL()` when verifying pixels.
