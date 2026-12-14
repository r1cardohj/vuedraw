# Makima

VueDraw’s flagship showcase: a Typora-class Markdown note editor.

```bash
npm run dev:md
```

**MVP surface**

- Split `TextArea` editor + Goldmark `Markdown` preview (toggleable)
- Open / Save / Save As via native dialogs + `fs`
- Application menu, system tray, optional second window
- Sidebar with recent files (persisted under appData `makima/recent.json`)
- Format toolbar (bold / italic / code / heading / list)
- About + unsaved-change Dialogs, Toast save feedback

No WebView, no npm web UI kits, no Obsidian plugins.
