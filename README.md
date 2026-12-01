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
- An OpenGL 3.3 compatible Windows environment
- Go 1.26 or newer only for `"host": "go"` applications or native host development

## Create an application

```bash
npx @vuedraw/cli new my-app
cd my-app
npm install
npm run dev
```

Use `npx @vuedraw/cli init [dir]` to scaffold into the current or specified directory without overwriting existing files.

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
```

## Build

```bash
npm run build
```

With an installed platform host package, the command produces `counter.exe` and an adjacent `app.js` in `apps/counter/dist/desktop`; distribute both files together. No Go installation is required.

Use `npm run build -- --single` to append the application bundle to the host and produce one standalone executable. Development builds keep `app.js` external for inspection and pass it to the host internally. The host's optional `-app` flag can override the default bundle path.

## Current capabilities

- Vue SFC and Composition API through a custom `@vue/runtime-core` renderer
- `View`, `Text`, `Button`, and controlled single-line `Input` components
- Basic class styles, inline style objects, and a small Flex subset
- Reactive updates through goja and a native bridge
- Promise-based native invocation with UI-thread result delivery
- Async file and HTTP APIs through `@vuedraw/native`
- Development-only component HMR through Vue's HMR runtime
- Custom OpenGL shaders for rectangles and rounded rectangles
- CPU-rasterized glyph images rendered as cached GPU textures
- System font fallback for CJK and other glyphs missing from the embedded fonts
- IME composition input on Windows (committed text via IMM32)
- Win32 pointer events, keyboard input, focus, resizing, and on-demand redraws
- Zero CGo and no third-party windowing or graphics engine

## Checks

```bash
npm test
npm run typecheck
go vet ./...
```

`npm test` runs all Vitest suites, followed by the Go test suite.

With the Counter desktop window running on Windows:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/desktop-smoke.ps1
```

With the Todo desktop window running:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/todo-smoke.ps1
```

## Native APIs

```ts
import { fetch, readFile, writeFile } from '@vuedraw/native'

await writeFile('settings.json', '{"theme":"dark"}')
const settings = await readFile('settings.json')

const response = await fetch('https://api.example.com/todos')
const todos = await response.json()
```

Relative file paths use an application-specific config directory by default. `cwd` and `absolute` bases, Base64 files, directory operations, request headers, bodies, and timeouts are also supported.

Generated applications are Go modules: `main.go` calls `vuedraw.NewApp`/`App.Run` from `github.com/r1cardohj/vuedraw`, and `commands.go` registers an `app.echo` example through `native.Register`. The default `"host": "prebuilt"` mode in `vuedraw.config.json` runs the prebuilt host and ignores the Go code, so no Go installation is required. Set `"host": "go"` to build the application module itself, compiling your commands into the executable (Go 1.26 or newer). Custom commands use the same Promise-based `invoke` API. Restart `npm run dev` after changing Go code.

## Repository layout

```text
packages/core/               Vue renderer, layout, styles, and events
packages/renderer-interface/ Host, layout, and render-command interfaces
packages/native/             Promise-based native APIs
packages/renderer-desktop/   goja RenderHost adapter
packages/cli/                Scaffolding, Vite config, and application commands
packages/host-win32-x64/     Windows x64 prebuilt host package
packages/components/         View, Text, Button, and Input
apps/counter/                Counter Vue SFC example
apps/todo/                   Todo input and list example
vuedraw.go, bundle.go        Public Go library: NewApp/Run and bundle loading
internal/host/               goja and the custom Windows backend
cmd/vuedraw-host/            Prebuilt host entry point
native/                      Public Go command registry
scripts/                     Desktop smoke checks
```

See `docs/desktop.md` for the current native architecture. All documentation is descriptive of the current experiment and does not constitute a compatibility promise.
