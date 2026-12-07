# VueDraw

<img width="480" height="480" alt="image" src="https://github.com/user-attachments/assets/e2ceffb9-8cc1-4828-a2d0-2c0eaeb69270" />

VueDraw is an experimental desktop UI framework built with Vue SFC, a custom Vue renderer, goja, and a lightweight native backend written in Go.

> [!WARNING]
> VueDraw is an experiment, not a production-ready framework. No API stability, backward compatibility, platform support, rendering consistency, or performance guarantees are provided. Public interfaces, behavior, and architecture may change or be removed at any time.

## Current status

- Windows backend using Win32, purego, WGL, and OpenGL 3.3.
- macOS backend using Cocoa and Metal through purego, with Retina rendering and IME composition.
- Linux currently contains only a compilable platform stub, not a working window implementation.
- Browser support is limited to an experimental WASM host for documentation and component demos, not a general-purpose web backend. See `web/wasm/README.md`.
- No accessibility support.
- APIs and rendering behavior are expected to change frequently.

## Requirements

- Node.js 22 or newer for SFC builds
- Go 1.26 or newer
- Windows with OpenGL 3.3 support, or macOS with a Metal-capable GPU

## Create an application

```bash
npx @vuedraw/cli new my-app
cd my-app
npm install
npm run dev
```

Use `npx @vuedraw/cli init [dir]` to scaffold into the current or specified directory without overwriting existing files.

## Window configuration

Declare the initial native window in `vuedraw.config.json` at the application root:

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

The CLI validates this file and embeds its settings in `app.js`; development builds, split bundles, and standalone executables use the same configuration. Width, height, and minimum dimensions must be positive integers. `resizable` defaults to true. Values explicitly set through `vuedraw.Options` in `main.go` take precedence. Component layout remains in Vue and CSS.

The optional `fs`, `http`, and `markdown` native features are disabled by default. Application builds import and compile only the enabled feature packages, so disabled implementations do not enter the executable. `markdown` backs the `Markdown` component in `@vuedraw/components`. Generic or precompiled hosts contain the implementations but enforce the same feature allowlist at runtime. After changing `native.features`, restart `npm run dev` to rebuild the Go host.

## Run

```bash
npm install
npm run dev
```

The root command starts the Counter example. Development mode applies style-only updates without replacing components, rerenders SFC template changes in place, and reloads the affected component after script changes, including the root component. Non-SFC changes fall back to a full application reload. Build errors preserve the current application.

Each application also owns its development command:

```bash
npm run dev --workspace @vuedraw/counter
npm run dev:todo
npm run dev:canvas
npm run dev:paint
npm run dev:windows
```

## Build

```bash
npm run build
```

The command builds the application's Go module and produces one standalone `counter.exe` (Windows) or `counter` (macOS) in `apps/counter/dist/desktop`. The default build uses `go:embed` to compile `app.js` into the executable; no adjacent bundle is required.

Use `vuedraw build --split` to produce the executable plus an adjacent `app.js` instead. Development builds also keep `app.js` external for inspection and HMR. The optional `-app` flag can override the default bundle path. `--single` remains accepted as an explicit alias for the default behavior.

When `--host` supplies a precompiled host, a standalone build cannot use `go:embed`; that path retains the appended-bundle format. Use `--host ... --split` for a precompiled host with an external bundle.

To run a bundle with the generic host instead of an application module:

```bash
go run github.com/r1cardohj/vuedraw/cmd/vuedraw-host@latest -app app.js
```

## Native UI core

Vue updates are serialized into a declaration tree with stable node IDs. `internal/ui` performs Flex layout, text measurement, scrolling, hit testing, clipping, and display-list generation in Go. Native wheel and scrollbar gestures reuse that tree without running Vue on every animation frame. Virtual lists notify Vue only when their visible range changes.

## Current capabilities

- Vue SFC and Composition API through a custom `@vue/runtime-core` renderer
- `View`, `Text`, `Button`, controlled single-line `Input` with a native blinking caret, `ScrollView`, and virtualized `VirtualList` components
- `Canvas` with a Canvas2D-style command recorder (paths, beziers, arcs, fills, strokes, text, transforms) rasterized natively into GPU textures, and `ContextMenu` opened by right click or Ctrl+click
- macOS-style `Select` pop-up menus and hover `Tooltip`s on a shared `Popper` anchoring layer (flip, shift, edge margins) rendered by `PopperHost` above scroll clipping
- Basic class styles, inline style objects, a small Flex subset, and nested scroll clipping
- Time-based smooth wheel scrolling, draggable scrollbar thumbs with pressed-state transitions, and pointer capture outside the window
- Fixed-height list virtualization with overscan and stable item keys
- Reactive updates through goja and a native bridge
- Promise-based native invocation with UI-thread result delivery
- Async file and HTTP APIs through `@vuedraw/native`
- Development-only component HMR through Vue's HMR runtime
- Custom OpenGL and Metal shaders for rectangles and rounded rectangles
- CPU-rasterized glyph images rendered as cached GPU textures, with Retina-scale rasterization on macOS
- System font fallback for CJK and other glyphs missing from the embedded fonts
- IME composition input through IMM32 on Windows and `NSTextInputClient` on macOS
- Native pointer and wheel events, right-click `contextmenu` events, animation-frame scheduling, keyboard input, focus, resizing, minimum window sizes, and on-demand redraws on both platforms
- Zero CGo and no third-party windowing or graphics engine

## Checks

GitHub Actions (`.github/workflows/ci.yml`) runs on every pull request and on pushes to `master`/`main`:

- **Go** on Ubuntu: `go test ./...`, root `go vet`, and the same app-module vets/`go test` steps as `npm run test:go` (plus `apps/styles` vet). Pango/Cairo are installed so Linux text tests can run headlessly.
- **JavaScript** on Ubuntu: `npm ci`, `npm run build:cli`, `npm run test:unit` (Vitest), and `npm run typecheck`.
- **WASM browser smoke** on Ubuntu: builds the `js/wasm` host and Counter bundle, then verifies startup native invocation and click interaction in headless Chrome.

CI does **not** open Win32/Cocoa windows, exercise GPU backends, or run the PowerShell desktop smokes. Those need a real Windows or macOS machine.

Locally:

```bash
npm test
npm run typecheck
go vet ./...
```

`npm test` runs all Vitest suites, followed by the Go test suite. Build the CLI first (`npm run build:cli`) if Vitest scaffold coverage is needed on a clean checkout.

On Windows, `npm run test:release` builds the CLI and Counter, launches the standalone embedded executable, then verifies that a split build loads its external `app.js`. The test checks window titles, dimensions, minimum sizes, and resizable styles, and closes every process it starts.

With the Counter desktop window running on Windows:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/desktop-smoke.ps1
```

With the Todo desktop window running:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/todo-smoke.ps1
```

With the Windows (multi-window) desktop example running:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/windows-smoke.ps1
```

The multi-window smoke opens secondary windows, verifies both runtimes stay interactive, moves focus back to the primary window, closes secondaries from both sides, and rechecks primary hit-testing after each close.

## Native APIs

Enable `fs` and/or `http` in `vuedraw.config.json` before using these APIs. Calls to disabled features reject their Promise.

```ts
import { fetch, readFile, writeFile } from '@vuedraw/native'

await writeFile('settings.json', '{"theme":"dark"}')
const settings = await readFile('settings.json')

const response = await fetch('https://api.example.com/todos')
const todos = await response.json()
```

Relative file paths use an application-specific config directory by default. `cwd` and `absolute` bases, Base64 files, directory operations, request headers, bodies, and timeouts are also supported.

File dialogs (`openFile`, `saveFile`, `openDirectory`) are always available host builtins — no `native.features` flag. They run on the UI thread and resolve to `{ canceled, paths? }`:

```ts
import { openFile, saveFile, openDirectory } from '@vuedraw/native'

const opened = await openFile({
  title: 'Open Markdown',
  filters: [{ name: 'Markdown', extensions: ['md', 'txt'] }],
  multiple: true,
})
if (!opened.canceled) {
  console.log(opened.paths)
}

const saved = await saveFile({ title: 'Save As', defaultPath: 'note.md' })
const folder = await openDirectory({ title: 'Choose folder' })
```

System menus (`setApplicationMenu`, `onMenuClick`) are always-available host builtins on the same UI-thread path. Pass a template of top-level submenus; leaf items need an `id` and may include `accelerator` (`CmdOrCtrl+O`, `Ctrl+S`, …). Clicks are delivered to `onMenuClick` listeners:

```ts
import { onMenuClick, setApplicationMenu } from '@vuedraw/native'

onMenuClick((id) => {
  if (id === 'file.open') { /* … */ }
})

await setApplicationMenu([
  {
    label: 'File',
    submenu: [
      { id: 'file.open', label: 'Open…', accelerator: 'CmdOrCtrl+O' },
      { type: 'separator' },
      { id: 'file.save', label: 'Save', accelerator: 'CmdOrCtrl+S' },
    ],
  },
  {
    label: 'Help',
    submenu: [{ id: 'help.about', label: 'About' }],
  },
])
```

System tray (`createTray`, `setTrayTooltip`, `setTrayImage`, `setTrayContextMenu`, `destroyTray`, `onTrayClick`, `onTrayMenuClick`) is supported on Windows and macOS on the same UI-thread path. Context menus reuse the menu item model but allow flat top-level leaves (Show / Quit). Left-clicks go to `onTrayClick`; menu selections go to `onTrayMenuClick`. Pair with `showWindow` / `quitApp` for tray actions. Linux currently returns an unavailable error (no tray backend yet):

```ts
import {
  createTray,
  onTrayClick,
  onTrayMenuClick,
  quitApp,
  setTrayContextMenu,
  showWindow,
} from '@vuedraw/native'

onTrayClick(() => {
  void showWindow()
})
onTrayMenuClick((id) => {
  if (id === 'tray.show') void showWindow()
  if (id === 'tray.quit') void quitApp()
})

await createTray({ tooltip: 'VueDraw' })
await setTrayContextMenu([
  { id: 'tray.show', label: 'Show' },
  { type: 'separator' },
  { id: 'tray.quit', label: 'Quit' },
])
```

### Multi-window (model A)

Each window has its own goja runtime and Vue root. Application menu and system tray stay process-wide on the **primary** window (secondary runtimes ignore `setApplicationMenu` / `createTray`); `showWindow()` focuses primary (or a specific id), and `quitApp()` tears down every window plus the tray. Host injects `__vuedrawWindowId` (`"primary"` | `"secondary"`) before the bundle runs.

```ts
import { closeWindow, onWindowClose, openWindow, showWindow } from '@vuedraw/native'

onWindowClose((id) => {
  console.log('closed', id)
})

const { id } = await openWindow({ title: 'Preview', width: 720, height: 560 })
await showWindow(id)
await closeWindow(id)
```

`openWindow({ entry: 'main' })` (default) reuses the primary JS bundle in a fresh runtime. A custom `entry` path may point at another `.js` bundle; `url` is reserved long-term and there is no plan to support it. Linux has no window backend (same as today).

The `apps/windows` example exercises the full multi-window lifecycle: open, focus, close from either window, close notifications, and primary-window interactivity after secondary windows close.

Applications are Go modules: `main.go` calls `vuedraw.NewApp`/`App.Run` from `github.com/r1cardohj/vuedraw`, and `commands.go` registers an `app.echo` example through `native.Register`. `npm run dev` and `npm run build` compile this module, so your commands are always part of the executable. Custom commands use the same Promise-based `invoke` API. Restart `npm run dev` after changing Go code.

## Documentation site

VuePress 2 docs live under `docs/` (one component per page; shell APIs under `docs/shell/`). Preview:

```bash
npm install
npm run build:wasm    # js/wasm host + per-component demo bundles
npm run docs:dev      # http://localhost:8080
```

Static build: `npm run docs:build` → `docs/.vuepress/dist`. See `docs/README-DOCS.md`.

## Repository layout

```text
packages/core/               Vue renderer and declaration serialization
packages/renderer-interface/ Host, layout, and render-command interfaces
packages/native/             Promise-based native APIs
native/fs, native/http       Optional native command implementations
packages/renderer-desktop/   goja RenderHost adapter
packages/cli/                Scaffolding, Vite config, and application commands
packages/components/         View, Text, Button, Input, ScrollView, VirtualList, Canvas, ContextMenu
apps/counter/                Counter Vue SFC example
apps/todo/                   Todo input and list example
apps/canvas/                 Canvas drawing and context menu example
apps/paint/                  Pointer painting with layered canvases
apps/windows/                Multi-window lifecycle example
docs/                        VuePress documentation site
web/wasm/                    js/wasm host, gallery, and embed page
vuedraw.go, bundle.go        Public Go library: NewApp/Run and bundle loading
internal/ui/                 Platform-independent Go layout, scrolling, and display lists
internal/host/               goja and the custom Windows/macOS backends
cmd/vuedraw-host/            Generic host entry point
native/                      Public Go command registry
scripts/                     Desktop smoke checks and wasm/docs helpers
```

See `internal/host/README.md` for the current native architecture. All documentation is descriptive of the current experiment and does not constitute a compatibility promise.
