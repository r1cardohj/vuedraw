# System tray

Supported on Windows and macOS. Linux returns unavailable. Context menus reuse the menu item model but allow flat top-level leaves (Show / Quit).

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

Also available: `setTrayTooltip`, `setTrayImage`, `destroyTray`. Like the application menu, tray ownership stays on the primary window.
