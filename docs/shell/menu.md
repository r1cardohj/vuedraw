# System menu

`setApplicationMenu` installs a native application/window menu. Leaf items need an `id`; accelerators use Electron-style chords (`CmdOrCtrl+O`, `Ctrl+S`, …). Clicks arrive through `onMenuClick`.

```ts
import { onMenuClick, setApplicationMenu } from '@vuedraw/native'

onMenuClick((id) => {
  if (id === 'file.open') {
    // …
  }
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

Under multi-window Model A, the menu stays process-wide on the **primary** window — secondary runtimes ignore `setApplicationMenu`.

On Windows, popup menus stay native (`HMENU` / owner-draw) and are painted in a Typora-like style: soft DWM shadow, rounded corners, Segoe UI / system menu sans-serif (not SimSun), left labels with right-aligned shortcuts, macOS-style blue selection hover, muted disabled text, and separators with side margins. macOS keeps the system `NSMenu` look.
