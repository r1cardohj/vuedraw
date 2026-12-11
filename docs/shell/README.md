# Native shell overview

Host builtins on Windows and macOS (Linux stubs return unavailable). These APIs run on the UI thread through `@vuedraw/native` and do **not** require `native.features`.

| Area | Entry points | Notes |
| --- | --- | --- |
| File dialogs | `openFile`, `saveFile`, `openDirectory` | Resolve to `{ canceled, paths? }` |
| System menu | `setApplicationMenu`, `onMenuClick` | Process-wide on the **primary** window |
| System tray | `createTray`, `setTrayContextMenu`, … | Windows/macOS; pair with `showWindow` / `quitApp` |
| Multi-window | `openWindow`, `closeWindow`, `showWindow`, `onWindowClose` | Model A: one JS runtime + Vue root per window |

The js/wasm docs host intentionally leaves shell bridges unavailable — demos below are desktop-only.

## Pages

- [File dialogs](./dialogs.md)
- [System menu](./menu.md)
- [System tray](./tray.md)
- [Multi-window (Model A)](./window.md)
