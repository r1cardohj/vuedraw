# VueDraw

VueDraw is an experimental desktop UI framework built with Vue SFC, a custom Vue renderer, goja, and a lightweight native backend written in Go.

> [!WARNING]
> VueDraw is an experiment, not a production-ready framework. No API stability, backward compatibility, platform support, rendering consistency, or performance guarantees are provided. Public interfaces, behavior, and architecture may change or be removed at any time.

## Current status

- Windows prototype using Win32, purego, WGL, and OpenGL 3.3.
- Linux and macOS currently contain only compilable platform stubs, not working window implementations.
- No browser backend or accessibility.
- APIs and rendering behavior are expected to change frequently.

## Requirements

- Node.js 22 or newer for SFC builds
- Go 1.26 or newer
- An OpenGL 3.3 compatible Windows environment

## Run

```bash
npm install
npm run dev
```

The root command starts the Counter example. Development mode rerenders SFC template changes in place and reloads the affected component after script or style changes, including the root component. Non-SFC changes fall back to a full application reload. Build errors preserve the current application.

Each application also owns its development command:

```bash
npm run dev --workspace @vuedraw/counter
npm run dev:todo
```

## Build

```bash
npm run build
```

The command produces a single `apps/counter/dist/desktop/counter.exe`. The application bundle and fonts are embedded in the executable, so no adjacent JavaScript file is required.

Development builds keep `app.js` external for inspection and pass it to the host internally. The `vuedraw` CLI manages Vite, Go, bundle paths, and embedding. The host's optional `-app` flag can override the embedded bundle for advanced use.

## Current capabilities

- Vue SFC and Composition API through a custom `@vue/runtime-core` renderer
- `View`, `Text`, `Button`, and controlled single-line `Input` components
- Basic class styles, inline style objects, and a small Flex subset
- Reactive updates through goja and a native bridge
- Development-only component HMR through Vue's HMR runtime
- Custom OpenGL shaders for rectangles and rounded rectangles
- CPU-rasterized glyph images rendered as cached GPU textures
- System font fallback for CJK and other glyphs missing from the embedded fonts
- IME composition input on Windows (committed text via IMM32)
- Win32 pointer events, keyboard input, focus, resizing, and on-demand redraws
- Zero CGo and no third-party windowing or graphics engine

## Measurements

The current Counter example produced the following results on one Windows development machine. These are observations, not performance guarantees.

| Metric | Observed result |
|---|---:|
| Full `npm run build` | Approximately 7.8 seconds |
| Desktop executable | Approximately 12 MB |
| Working set in GPU mode | Approximately 73.5 MB |
| Private memory in GPU mode | Approximately 50 MB |
| CPU increase while idle for 3 seconds | None observed |

## Checks

```bash
npm test
npm run typecheck
go -C desktop vet ./...
```

`npm test` runs the Vitest suites for layout, events, and reactive rendering, followed by the Go tests for text measurement, color parsing, font caching, and CPU rasterization.

With the Counter desktop window running on Windows:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/desktop-smoke.ps1
```

With the Todo desktop window running:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/todo-smoke.ps1
```

## Repository layout

```text
packages/core/               Vue renderer, layout, styles, and events
packages/renderer-interface/ Host, layout, and render-command interfaces
packages/renderer-desktop/   goja RenderHost adapter
packages/cli/                Application development and build commands
packages/components/         View, Text, Button, and Input
apps/counter/                Counter Vue SFC example
apps/todo/                   Todo input and list example
desktop/                     goja and the custom Windows backend
build/                       Vite SFC style compilation
scripts/                     Desktop smoke checks
```

See `docs/desktop.md` for the current native architecture. All documentation is descriptive of the current experiment and does not constitute a compatibility promise.
