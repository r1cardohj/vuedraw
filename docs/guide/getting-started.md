# Getting started

VueDraw apps are Vue SFCs rendered by a custom `@vue/runtime-core` host, executed in goja, and painted by a native Windows/macOS backend (or the js/wasm Canvas2D presenter for docs demos).

## Requirements

- Node.js 22+
- Go 1.26+
- Windows with OpenGL 3.3, or macOS with Metal

## Scaffold

```bash
npx @vuedraw/cli new my-app
cd my-app
npm install
npm run dev
```

Or initialize into an existing directory without clobbering files:

```bash
npx @vuedraw/cli init [dir]
```

## Window config

Declare the initial native window in `vuedraw.config.json`:

```json
{
  "window": {
    "title": "Todo",
    "width": 800,
    "height": 600,
    "minWidth": 480,
    "minHeight": 360,
    "resizable": true
  },
  "native": {
    "features": ["fs", "http", "markdown"]
  }
}
```

Optional `native.features` gate `fs`, `http`, and `markdown`. File dialogs, menus, tray, and multi-window are host builtins — they do not need a features flag.

## Run examples from this repo

```bash
npm install
npm run dev            # Counter
npm run dev:todo
npm run dev:windows    # multi-window Model A
```

## Docs site (this site)

```bash
npm run build:wasm     # builds vuedraw.wasm + demo bundles
npm run docs:dev       # VuePress at http://localhost:8080
```

Without WASM artifacts, pages still render; live canvases show a short prepare hint.

See the root `README.md` for build, smoke tests, and architecture notes.
