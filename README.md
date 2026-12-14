# VueDraw

<img width="480" height="480" alt="VueDraw" src="https://github.com/user-attachments/assets/e2ceffb9-8cc1-4828-a2d0-2c0eaeb69270" />

**Docs:** [https://r1cardohj.github.io/vuedraw/](https://r1cardohj.github.io/vuedraw/) — getting started, native shell APIs, and per-component WASM demos.

VueDraw is an experimental desktop UI framework: Vue SFC + a custom Vue renderer, [moejs](https://github.com/MoeForge/moejs) (alpha), and a lightweight native Go host (Win32/OpenGL, Cocoa/Metal).

**No WebView. No Electron.** Apps are not wrapped Chromium — layout and paint run in the native Go host.

> [!WARNING]
> Experiment only — no API stability, platform, rendering, or performance guarantees. Interfaces may change or disappear at any time.

## Status

- **Windows** / **macOS** backends work; **Linux** is a compile stub only.
- **Browser:** js/wasm host for docs/demos only — not a production web runtime.
- **Accessibility:** keyboard navigation and initial Windows UI Automation / macOS NSAccessibility bridges cover Button, Text, Input, CheckBox, and Dialog. Other components and advanced accessibility features remain incomplete.

## Requirements

- Node.js 22+
- Go 1.26+
- Windows (OpenGL 3.3) or macOS (Metal)

## Quick start

```bash
npx @vuedraw/cli new my-app
cd my-app
npm install
npm run dev
```

Or `npx @vuedraw/cli init [dir]` into an existing directory.

From this repo:

```bash
npm install
npm run dev            # Counter
npm run dev:todo
npm run dev:md         # Makima — flagship Markdown note editor
npm run dev:windows    # multi-window Model A
```

Window size/title and optional `native.features` (`fs`, `http`, `markdown`) go in `vuedraw.config.json`; `http` also allows `http(s)` image sources (local paths and data URLs need no flag). Build with `npm run build` (embedded `app.js` by default; `vuedraw build --split` for an adjacent bundle). Run `vuedraw release` to create installers in `dist/release`; use `--install-nsis` on Windows to download NSIS automatically when needed. Use `--platform darwin/arm64,darwin/amd64,windows/amd64,windows/arm64` for cross-compiled targets and `--version 1.2.3` to override the release version. Release metadata and custom `.icns`/`.ico` icons are configured under `release`; the VueDraw logo is used by default. DMGs require macOS, and Windows installers use NSIS. Windows `build` and `release` executables embed the configured or default VueDraw icon automatically.

## Where to read next

| Topic | Link |
| --- | --- |
| Documentation site | https://r1cardohj.github.io/vuedraw/ |
| Getting started | https://r1cardohj.github.io/vuedraw/guide/getting-started.html |
| Shell APIs (dialogs, menu, tray, windows) | https://r1cardohj.github.io/vuedraw/shell/ |
| Components | https://r1cardohj.github.io/vuedraw/components/ |
| Local docs preview | `npm run build:wasm && npm run docs:dev` — see `docs/README-DOCS.md` |
| Native host notes | `internal/host/README.md` |

## Checks

CI (`.github/workflows/ci.yml`): Go tests/vet, Vitest + typecheck, WASM browser smoke, VuePress docs build. Desktop GPU smokes stay local (`scripts/*-smoke.ps1` on Windows/macOS). `scripts/accessibility-smoke.swift` validates the Todo NSAccessibility workflow against a running macOS Todo process; compile it with `swiftc` and grant the resulting executable Accessibility permission.

```bash
npm run build:cli
npm test
npm run typecheck
# Counter/Todo on moejs are covered by go test ./internal/host -run Moejs
```

Optional experimental moejs JIT is **build/release only** (default **off**; CI stays interpreter-only). No runtime env toggle. Set `"moejs": { "jit": true }` in `vuedraw.config.json` to make it the project default for `vuedraw dev|build|release`; `--jit` / `--no-jit` override it, and changing it requires restarting `vuedraw dev` (the host is built once at startup).

```bash
# Interpreter-only (default, smaller)
go -C examples/counter build -o counter .
vuedraw build
vuedraw release

# JIT-capable binary (-tags moejs_jit; JIT is on in that binary)
go -C examples/counter build -tags moejs_jit -o counter .
vuedraw build --jit
vuedraw release --jit   # artifacts under dist/release/<os>-<arch>-jit

# Project default (build-time only; CLI flags win):
#   "moejs": { "jit": true } in vuedraw.config.json
vuedraw build --no-jit  # force the interpreter build even when config says true

# Ship both: run release twice (--jit and --no-jit), or use
# Actions → Desktop release → workflow_dispatch (jit / both).
# See internal/host/README.md
```
