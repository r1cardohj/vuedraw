# File dialogs

Always-available host builtins. No `native.features` flag.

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

## Result shape

```ts
interface DialogResult {
  canceled: boolean
  paths?: string[]
}
```

Options accept `title`, `defaultPath`, `filters`, and `multiple` (open file only). Calls run on the UI thread.
