<template>
  <View class="container">
    <View class="toolbar">
      <Button class="tool" @click="openMarkdown">Open</Button>
      <Button class="tool" @click="saveMarkdown">Save</Button>
      <Button v-if="isPrimaryWindow" class="tool secondary" @click="openSecondWindow">New Window</Button>
      <Button v-if="isPrimaryWindow && childWindowId" class="tool secondary" @click="closeSecondWindow">Close Window</Button>
      <Button v-if="!isPrimaryWindow" class="tool secondary" @click="closeSelf">Close</Button>
      <Text class="path">{{ pathLabel }}</Text>
    </View>
    <View class="panes">
      <ScrollView class="pane editor-pane">
        <TextArea v-model="draft" class="editor" placeholder="Write markdown…" />
      </ScrollView>
      <ScrollView class="pane preview">
        <Markdown :source="draft" />
      </ScrollView>
    </View>
  </View>
</template>

<script setup lang="ts">
import { computed, ref } from '@vuedraw/core'
import {
  closeWindow,
  createTray,
  onMenuClick,
  onTrayClick,
  onTrayMenuClick,
  onWindowClose,
  openFile,
  openWindow,
  quitApp,
  readFile,
  saveFile,
  setApplicationMenu,
  setTrayContextMenu,
  showWindow,
  writeFile,
} from '@vuedraw/native'

const isPrimaryWindow =
  (globalThis as { __vuedrawWindowId?: string }).__vuedrawWindowId !== 'secondary'

const draft = ref('# Hello Markdown\n\nType on the left, see the preview on the right.\n\nSome **bold**, *italic*, and `inline code` in one paragraph.\n\n- [x] Go parser\n- [ ] TextArea\n\n```go\nfmt.Println("hi")\n```\n\n| Strategy | Per token |\n|:--|--:|\n| Re-parse all | O(n) |\n| **MyGo** | O(open block) |\n\n[Read the guide](https://example.com/guide), or [mail us](mailto:hi@example.com).\n\n![Go gopher](https://go.dev/doc/gopher/frontpage.png)\n')
const filePath = ref('')
const status = ref(isPrimaryWindow ? '' : 'Secondary window')
const childWindowId = ref('')
const openingWindow = ref(false)
const closingWindow = ref(false)
const windowBusy = computed(() => openingWindow.value || closingWindow.value)

const pathLabel = computed(() => {
  if (status.value) return status.value
  return filePath.value || 'No file chosen'
})

const markdownFilters = [{ name: 'Markdown', extensions: ['md', 'markdown', 'txt'] }]
const absolute = { base: 'absolute' as const }

function isRealPath(path: string): boolean {
  return path.includes('/') || path.includes('\\')
}

async function openMarkdown(): Promise<void> {
  status.value = ''
  const result = await openFile({
    title: 'Open Markdown',
    filters: markdownFilters,
  })
  const path = result.paths?.[0]
  if (result.canceled || !path) {
    status.value = '(open canceled)'
    return
  }
  try {
    draft.value = await readFile(path, absolute)
    filePath.value = path
    status.value = ''
  } catch (error) {
    status.value = `Open failed: ${error instanceof Error ? error.message : String(error)}`
  }
}

async function saveMarkdown(): Promise<void> {
  status.value = ''
  let path = filePath.value
  if (!isRealPath(path)) {
    const result = await saveFile({
      title: 'Save Markdown',
      defaultPath: 'note.md',
      filters: markdownFilters,
    })
    path = result.paths?.[0] ?? ''
    if (result.canceled || !path) {
      status.value = '(save canceled)'
      return
    }
  }
  try {
    await writeFile(path, draft.value, absolute)
    filePath.value = path
    status.value = `Saved ${path}`
  } catch (error) {
    status.value = `Save failed: ${error instanceof Error ? error.message : String(error)}`
  }
}

async function saveMarkdownAs(): Promise<void> {
  status.value = ''
  const result = await saveFile({
    title: 'Save Markdown As',
    defaultPath: isRealPath(filePath.value) ? filePath.value : 'note.md',
    filters: markdownFilters,
  })
  const path = result.paths?.[0]
  if (result.canceled || !path) {
    status.value = '(save canceled)'
    return
  }
  try {
    await writeFile(path, draft.value, absolute)
    filePath.value = path
    status.value = `Saved ${path}`
  } catch (error) {
    status.value = `Save failed: ${error instanceof Error ? error.message : String(error)}`
  }
}

const recentPlaceholders: Record<string, string> = {
  'file.recent.readme': 'README.md',
  'file.recent.notes': 'notes.md',
  'file.recent.draft': 'draft.md',
}

function handleMenuClick(id: string): void {
  switch (id) {
    case 'file.open':
      void openMarkdown()
      break
    case 'file.save':
      void saveMarkdown()
      break
    case 'file.saveAs':
      void saveMarkdownAs()
      break
    case 'file.recent.readme':
    case 'file.recent.notes':
    case 'file.recent.draft':
      status.value = `Open Recent → ${recentPlaceholders[id]} (placeholder)`
      break
    case 'edit.copyPath':
      status.value = filePath.value ? `Path: ${filePath.value}` : 'No file path to copy'
      break
    case 'window.new':
      void openSecondWindow()
      break
    case 'window.closeChild':
      void closeSecondWindow()
      break
    case 'help.about':
      status.value = 'VueDraw Markdown — native menu / tray / multi-window demo'
      break
  }
}

async function openSecondWindow(): Promise<void> {
  // Do not disable the button while busy — a stuck/slow promise would swallow
  // clicks with no feedback. Coalesce in the handler and always update status.
  if (windowBusy.value) {
    status.value = closingWindow.value ? 'Close already in progress' : 'Window open already in progress'
    return
  }
  if (childWindowId.value) {
    // Focus the existing secondary instead of looking like a dead click.
    const id = childWindowId.value
    status.value = `Secondary already open (${id})`
    void showWindow(id).catch(() => {})
    return
  }
  openingWindow.value = true
  status.value = 'Opening window…'
  try {
    const opened = await openWindow({ title: 'Markdown Preview', width: 720, height: 560 })
    childWindowId.value = opened.id
    status.value = `Opened window ${opened.id}`
  } catch (error) {
    status.value = `New window failed: ${error instanceof Error ? error.message : String(error)}`
  } finally {
    openingWindow.value = false
  }
}

async function closeSecondWindow(): Promise<void> {
  if (windowBusy.value) {
    status.value = openingWindow.value ? 'Open already in progress' : 'Close already in progress'
    return
  }
  const id = childWindowId.value
  if (!id) {
    status.value = 'No secondary window'
    return
  }
  closingWindow.value = true
  status.value = `Closing window ${id}…`
  try {
    await closeWindow(id)
    if (childWindowId.value === id) {
      childWindowId.value = ''
    }
    status.value = `Closed window ${id}`
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error)
    if (childWindowId.value === id) {
      childWindowId.value = ''
    }
    status.value = `Close window failed: ${message}`
  } finally {
    closingWindow.value = false
  }
}

async function closeSelf(): Promise<void> {
  try {
    await closeWindow()
  } catch (error) {
    status.value = `Close failed: ${error instanceof Error ? error.message : String(error)}`
  }
}

if (isPrimaryWindow) {
  onMenuClick(handleMenuClick)
  onWindowClose((id) => {
    if (!id) return
    if (id === childWindowId.value) {
      childWindowId.value = ''
      if (!closingWindow.value) {
        status.value = `Window ${id} closed`
      }
    }
  })
  void setApplicationMenu([
    {
      label: 'File',
      submenu: [
        { id: 'file.open', label: 'Open…', accelerator: 'CmdOrCtrl+O' },
        {
          label: 'Open Recent',
          submenu: [
            { id: 'file.recent.readme', label: 'README.md' },
            { id: 'file.recent.notes', label: 'notes.md' },
            { id: 'file.recent.draft', label: 'draft.md' },
          ],
        },
        { type: 'separator' },
        { id: 'file.save', label: 'Save', accelerator: 'CmdOrCtrl+S' },
        { id: 'file.saveAs', label: 'Save As…', accelerator: 'CmdOrCtrl+Shift+S' },
      ],
    },
    {
      label: 'Edit',
      submenu: [{ id: 'edit.copyPath', label: 'Show Path' }],
    },
    {
      label: 'Window',
      submenu: [
        { id: 'window.new', label: 'New Window' },
        { id: 'window.closeChild', label: 'Close Secondary Window' },
      ],
    },
    {
      label: 'Help',
      submenu: [{ id: 'help.about', label: 'About' }],
    },
  ]).catch((error) => {
    status.value = `Menu failed: ${error instanceof Error ? error.message : String(error)}`
  })

  function handleTrayMenuClick(id: string): void {
    switch (id) {
      case 'tray.show':
        status.value = 'Tray → Show'
        void showWindow().catch((error) => {
          status.value = `Show failed: ${error instanceof Error ? error.message : String(error)}`
        })
        break
      case 'tray.quit':
        status.value = 'Tray → Quit'
        void quitApp().catch((error) => {
          status.value = `Quit failed: ${error instanceof Error ? error.message : String(error)}`
        })
        break
    }
  }

  onTrayClick(() => {
    status.value = 'Tray icon clicked'
    void showWindow().catch(() => {})
  })
  onTrayMenuClick(handleTrayMenuClick)

  void createTray({ tooltip: 'VueDraw Markdown' })
    .then(() =>
      setTrayContextMenu([
        { id: 'tray.show', label: 'Show' },
        { type: 'separator' },
        { id: 'tray.quit', label: 'Quit' },
      ]),
    )
    .catch((error) => {
      // Linux / headless hosts may stub tray — keep the markdown demo usable.
      status.value = `Tray unavailable: ${error instanceof Error ? error.message : String(error)}`
    })
}
</script>

<style>
.container {
  height: 100%;
  padding: 16;
  gap: 12;
  background-color: #f9fafb;
}
.toolbar {
  flex-direction: row;
  align-items: center;
  gap: 8;
  flex-shrink: 0;
  width: 100%;
  /* Keep toolbar above panes for hit-testing if the row ever overlaps. */
  z-index: 1;
}
.tool {
  padding-top: 8;
  padding-right: 14;
  padding-bottom: 8;
  padding-left: 14;
  background-color: #2563eb;
  border-radius: 8;
  color: #ffffff;
  font-size: 14;
  flex-shrink: 0;
}
.secondary {
  background-color: #4b5563;
}
.path {
  color: #4b5563;
  font-size: 13;
  flex-grow: 1;
  /* Status text must not steal clicks from neighboring toolbar buttons. */
  pointer-events: none;
}
.panes {
  flex-direction: row;
  align-items: stretch;
  gap: 12;
  flex-grow: 1;
  width: 100%;
}
.pane {
  width: 50%;
  background-color: #ffffff;
  border-radius: 8;
  padding: 12;
}
.editor {
  width: 100%;
}
.preview {
  gap: 12;
}
</style>
