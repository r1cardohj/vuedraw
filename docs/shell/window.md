# Multi-window (Model A)

Each window has its own moejs runtime and Vue root. Application menu and system tray stay process-wide on the **primary** window. The host injects `__vuedrawWindowId` (`"primary"` | secondary id) before the bundle runs.

```ts
import { closeWindow, onWindowClose, openWindow, showWindow } from '@vuedraw/native'

onWindowClose((id) => {
  console.log('closed', id)
})

const { id } = await openWindow({ title: 'Preview', width: 720, height: 560 })
await showWindow(id)
await closeWindow(id)
```

## Notes

- `openWindow({ entry: 'main' })` (default) reuses the primary JS bundle in a fresh runtime.
- A custom `entry` may point at another `.js` bundle; `url` is reserved and unsupported.
- `showWindow()` / `focusWindow()` without an id focus primary.
- `quitApp()` tears down every window plus the tray.
- Closing primary quits the app.
- See `examples/windows` and `scripts/windows-smoke.ps1` for a full lifecycle exercise.
