<template>
  <View class="shell">
    <View v-if="isPrimaryWindow" class="sidebar">
      <Text class="brand">Makima</Text>
      <Text class="brand-sub">Markdown notes</Text>
      <Button class="side-btn" @click="newDocument">New note</Button>
      <Button class="side-btn ghost" @click="openMarkdown">Open…</Button>
      <Text class="side-label">Recent</Text>
      <ScrollView class="recent-list">
        <View v-if="recent.length === 0" class="recent-empty">
          <Text class="muted">No recent files</Text>
        </View>
        <Button
          v-for="entry in recent"
          :key="entry.path"
          class="recent-item"
          :class="{ active: entry.path === filePath }"
          @click="openRecentPath(entry.path)"
        >
          {{ entry.name }}
        </Button>
      </ScrollView>
      <View class="side-foot">
        <Button class="side-btn ghost" @click="aboutOpen = true">About</Button>
      </View>
    </View>
    <View v-if="isPrimaryWindow" class="rail" />

    <View class="main">
      <View class="toolbar">
        <Button class="tool" @click="wrapSelection('**')">B</Button>
        <Button class="tool" @click="wrapSelection('*')">I</Button>
        <Button class="tool" @click="wrapSelection('`')">Code</Button>
        <Button class="tool" @click="prefixLine('# ')">H1</Button>
        <Button class="tool" @click="prefixLine('- ')">List</Button>
        <View class="tool-gap" />
        <Button class="tool secondary" @click="saveMarkdown">Save</Button>
        <Button class="tool secondary" @click="saveMarkdownAs">Save As</Button>
        <Button class="tool secondary" @click="showPreview = !showPreview">
          {{ showPreview ? 'Hide preview' : 'Show preview' }}
        </Button>
        <Button v-if="isPrimaryWindow" class="tool secondary" @click="openSecondWindow">Window</Button>
        <Button v-if="isPrimaryWindow && childWindowId" class="tool secondary" @click="closeSecondWindow">Close window</Button>
        <Button v-if="!isPrimaryWindow" class="tool secondary" @click="closeSelf">Close</Button>
        <Text class="path">{{ pathLabel }}</Text>
      </View>

      <View class="panes">
        <ScrollView class="pane editor-pane" :class="{ full: !showPreview }">
          <TextArea
            ref="editor"
            v-model="draft"
            class="editor"
            placeholder="Write markdown…"
          />
        </ScrollView>
        <ScrollView v-if="showPreview" class="pane preview">
          <Markdown :source="draft" :windowing="true" />
        </ScrollView>
      </View>
    </View>

    <ToastHost />
    <Dialog
      v-model="aboutOpen"
      title="About Makima"
      message="VueDraw’s flagship Markdown note editor — TextArea + Goldmark preview, native Open/Save, menu, tray, and multi-window. No WebView."
      confirm-text="OK"
      cancel-text=""
    />
    <Dialog
      v-model="quitOpen"
      title="Quit Makima?"
      message="Unsaved changes will be lost."
      confirm-text="Quit"
      cancel-text="Cancel"
      @confirm="confirmQuit"
    />
    <Dialog
      v-model="newOpen"
      title="Discard changes?"
      message="Start a new note and lose unsaved edits?"
      confirm-text="Discard"
      cancel-text="Cancel"
      @confirm="confirmNew"
    />
  </View>
</template>

<script setup lang="ts">
import { computed, ref, watch } from '@vuedraw/core'
import {
  showToast,
  type TextAreaExpose,
} from '@vuedraw/components'
import {
  closeWindow,
  createTray,
  exists,
  mkdir,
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
  type MenuItem,
} from '@vuedraw/native'

interface RecentEntry {
  path: string
  name: string
}

const WELCOME = `# Makima

A Typora-class Markdown note editor built with **VueDraw** — no WebView, no Electron.

Type on the left; Goldmark renders the preview on the right.

## Try

- **Bold**, *italic*, ~~struck~~, and \`inline code\`
- [ ] Checklist item
- [x] Go parser

\`\`\`go
fmt.Println("hello from Makima")
\`\`\`

| Feature | Host |
|:--|:--|
| Open / Save | native dialogs + fs |
| Preview | Markdown (Goldmark) |
| Menu / tray | system chrome |

[VueDraw docs](https://r1cardohj.github.io/vuedraw/)
`

const isPrimaryWindow =
  (globalThis as { __vuedrawWindowId?: string }).__vuedrawWindowId !== 'secondary'

const editor = ref<TextAreaExpose | null>(null)
const draft = ref(isPrimaryWindow ? WELCOME : '# Secondary window\n\nScratch pad for a second Makima window.\n')
const savedSnapshot = ref(draft.value)
const filePath = ref('')
const status = ref(isPrimaryWindow ? '' : 'Secondary window')
const childWindowId = ref('')
const openingWindow = ref(false)
const closingWindow = ref(false)
const showPreview = ref(true)
const aboutOpen = ref(false)
const quitOpen = ref(false)
const newOpen = ref(false)
const recent = ref<RecentEntry[]>([])

const windowBusy = computed(() => openingWindow.value || closingWindow.value)
const dirty = computed(() => draft.value !== savedSnapshot.value)

const pathLabel = computed(() => {
  if (status.value) return status.value
  const name = filePath.value ? basename(filePath.value) : 'Untitled'
  return dirty.value ? `${name} •` : name
})

const markdownFilters = [{ name: 'Markdown', extensions: ['md', 'markdown', 'txt'] }]
const absolute = { base: 'absolute' as const }
const RECENT_FILE = 'makima/recent.json'
const MAX_RECENT = 8

function basename(path: string): string {
  const parts = path.replace(/\\/g, '/').split('/')
  return parts[parts.length - 1] || path
}

function isRealPath(path: string): boolean {
  return path.includes('/') || path.includes('\\')
}

function notify(message: string, kind: 'info' | 'success' | 'error' = 'info'): void {
  showToast(message, { kind })
}

function wrapSelection(marker: string, endMarker = marker): void {
  const ed = editor.value
  if (!ed) return
  const { start, end } = ed.getSelection()
  const selected = draft.value.slice(start, end) || 'text'
  const next = `${draft.value.slice(0, start)}${marker}${selected}${endMarker}${draft.value.slice(end)}`
  const inner = start + marker.length
  ed.setValueAndSelection(next, inner, inner + selected.length)
}

function prefixLine(prefix: string): void {
  const ed = editor.value
  if (!ed) return
  const { start } = ed.getSelection()
  const before = draft.value.slice(0, start)
  const lineStart = Math.max(before.lastIndexOf('\n') + 1, 0)
  const next = `${draft.value.slice(0, lineStart)}${prefix}${draft.value.slice(lineStart)}`
  const caret = start + prefix.length
  ed.setValueAndSelection(next, caret, caret)
}

async function ensureRecentDir(): Promise<void> {
  if (!(await exists('makima'))) {
    await mkdir('makima')
  }
}

async function loadRecent(): Promise<void> {
  try {
    if (!(await exists(RECENT_FILE))) return
    const raw = await readFile(RECENT_FILE)
    const parsed = JSON.parse(raw) as RecentEntry[]
    if (Array.isArray(parsed)) {
      recent.value = parsed.filter((entry) => entry?.path && entry?.name).slice(0, MAX_RECENT)
    }
  } catch {
    recent.value = []
  }
}

async function pushRecent(path: string): Promise<void> {
  const entry: RecentEntry = { path, name: basename(path) }
  recent.value = [entry, ...recent.value.filter((item) => item.path !== path)].slice(0, MAX_RECENT)
  try {
    await ensureRecentDir()
    await writeFile(RECENT_FILE, JSON.stringify(recent.value, null, 2))
  } catch {
    // appData may be unavailable in some hosts; keep in-memory recent.
  }
  void refreshApplicationMenu()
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
  await loadPath(path)
}

async function openRecentPath(path: string): Promise<void> {
  if (dirty.value) {
    status.value = 'Save or discard changes before opening another file'
    notify('Unsaved changes — save first', 'error')
    return
  }
  await loadPath(path)
}

async function loadPath(path: string): Promise<void> {
  try {
    const content = await readFile(path, absolute)
    filePath.value = path
    status.value = ''
    savedSnapshot.value = content
    if (editor.value) editor.value.replaceDocument(content, 0)
    else draft.value = content
    await pushRecent(path)
    notify(`Opened ${basename(path)}`, 'success')
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error)
    status.value = `Open failed: ${message}`
    notify(`Open failed: ${message}`, 'error')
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
  await writePath(path)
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
  await writePath(path)
}

async function writePath(path: string): Promise<void> {
  try {
    await writeFile(path, draft.value, absolute)
    filePath.value = path
    savedSnapshot.value = draft.value
    status.value = ''
    await pushRecent(path)
    notify(`Saved ${basename(path)}`, 'success')
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error)
    status.value = `Save failed: ${message}`
    notify(`Save failed: ${message}`, 'error')
  }
}

function newDocument(): void {
  if (dirty.value) {
    newOpen.value = true
    return
  }
  confirmNew()
}

function confirmNew(): void {
  const next = '# New note\n\n'
  filePath.value = ''
  status.value = ''
  savedSnapshot.value = next
  if (editor.value) editor.value.replaceDocument(next, next.length)
  else draft.value = next
}

function requestQuit(): void {
  if (dirty.value) {
    quitOpen.value = true
    return
  }
  confirmQuit()
}

function confirmQuit(): void {
  void quitApp().catch((error) => {
    status.value = `Quit failed: ${error instanceof Error ? error.message : String(error)}`
  })
}

function buildRecentMenu(): MenuItem[] {
  if (recent.value.length === 0) {
    return [{ id: 'file.recent.empty', label: 'No Recent Files', enabled: false }]
  }
  return recent.value.map((entry, index) => ({
    id: `file.recent.${index}`,
    label: entry.name,
  }))
}

async function refreshApplicationMenu(): Promise<void> {
  if (!isPrimaryWindow) return
  try {
    await setApplicationMenu([
      {
        label: 'File',
        submenu: [
          { id: 'file.new', label: 'New', accelerator: 'CmdOrCtrl+N' },
          { id: 'file.open', label: 'Open…', accelerator: 'CmdOrCtrl+O' },
          {
            label: 'Open Recent',
            submenu: buildRecentMenu(),
          },
          { type: 'separator' },
          { id: 'file.save', label: 'Save', accelerator: 'CmdOrCtrl+S' },
          { id: 'file.saveAs', label: 'Save As…', accelerator: 'CmdOrCtrl+Shift+S' },
          { type: 'separator' },
          { id: 'file.quit', label: 'Quit', accelerator: 'CmdOrCtrl+Q' },
        ],
      },
      {
        label: 'Edit',
        submenu: [
          { id: 'edit.bold', label: 'Bold', accelerator: 'CmdOrCtrl+B' },
          { id: 'edit.italic', label: 'Italic', accelerator: 'CmdOrCtrl+I' },
          { id: 'edit.code', label: 'Inline Code' },
          { type: 'separator' },
          { id: 'edit.copyPath', label: 'Show Path' },
        ],
      },
      {
        label: 'View',
        submenu: [
          { id: 'view.togglePreview', label: 'Toggle Preview' },
        ],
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
        submenu: [{ id: 'help.about', label: 'About Makima' }],
      },
    ])
  } catch (error) {
    status.value = `Menu failed: ${error instanceof Error ? error.message : String(error)}`
  }
}

function handleMenuClick(id: string): void {
  if (id.startsWith('file.recent.') && id !== 'file.recent.empty') {
    const index = Number(id.slice('file.recent.'.length))
    const entry = recent.value[index]
    if (entry) void openRecentPath(entry.path)
    return
  }
  switch (id) {
    case 'file.new':
      newDocument()
      break
    case 'file.open':
      void openMarkdown()
      break
    case 'file.save':
      void saveMarkdown()
      break
    case 'file.saveAs':
      void saveMarkdownAs()
      break
    case 'file.quit':
      requestQuit()
      break
    case 'edit.bold':
      wrapSelection('**')
      break
    case 'edit.italic':
      wrapSelection('*')
      break
    case 'edit.code':
      wrapSelection('`')
      break
    case 'edit.copyPath':
      status.value = filePath.value ? `Path: ${filePath.value}` : 'No file path'
      if (filePath.value) notify(filePath.value)
      break
    case 'view.togglePreview':
      showPreview.value = !showPreview.value
      break
    case 'window.new':
      void openSecondWindow()
      break
    case 'window.closeChild':
      void closeSecondWindow()
      break
    case 'help.about':
      aboutOpen.value = true
      break
  }
}

async function openSecondWindow(): Promise<void> {
  if (windowBusy.value) {
    status.value = closingWindow.value ? 'Close already in progress' : 'Window open already in progress'
    return
  }
  if (childWindowId.value) {
    const id = childWindowId.value
    status.value = `Secondary already open (${id})`
    void showWindow(id).catch(() => {})
    return
  }
  openingWindow.value = true
  status.value = 'Opening window…'
  try {
    const opened = await openWindow({ title: 'Makima', width: 720, height: 560 })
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
    if (childWindowId.value === id) childWindowId.value = ''
    status.value = `Closed window ${id}`
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error)
    if (childWindowId.value === id) childWindowId.value = ''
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

watch(draft, () => {
  if (status.value.startsWith('Saved ') || status.value.startsWith('Opened ')) {
    status.value = ''
  }
})

if (isPrimaryWindow) {
  onMenuClick(handleMenuClick)
  onWindowClose((id) => {
    if (!id) return
    if (id === childWindowId.value) {
      childWindowId.value = ''
      if (!closingWindow.value) status.value = `Window ${id} closed`
    }
  })

  function handleTrayMenuClick(id: string): void {
    switch (id) {
      case 'tray.show':
        void showWindow().catch((error) => {
          status.value = `Show failed: ${error instanceof Error ? error.message : String(error)}`
        })
        break
      case 'tray.quit':
        requestQuit()
        break
    }
  }

  onTrayClick(() => {
    void showWindow().catch(() => {})
  })
  onTrayMenuClick(handleTrayMenuClick)

  void createTray({ tooltip: 'Makima' })
    .then(() =>
      setTrayContextMenu([
        { id: 'tray.show', label: 'Show Makima' },
        { type: 'separator' },
        { id: 'tray.quit', label: 'Quit' },
      ]),
    )
    .catch((error) => {
      status.value = `Tray unavailable: ${error instanceof Error ? error.message : String(error)}`
    })

  void loadRecent().then(() => refreshApplicationMenu())
}
</script>

<style>
.shell {
  height: 100%;
  flex-direction: row;
  background-color: #ececef;
}

.sidebar {
  width: 220;
  flex-shrink: 0;
  padding-top: 20;
  padding-right: 14;
  padding-bottom: 16;
  padding-left: 14;
  gap: 8;
  background-color: #e4e4e8;
}

.rail {
  width: 1;
  flex-shrink: 0;
  background-color: #d0d0d6;
}

.brand {
  color: #1d1d1f;
  font-size: 22;
  font-weight: 700;
}

.brand-sub {
  color: #6e6e73;
  font-size: 12;
  margin-bottom: 8;
}

.side-btn {
  padding-top: 8;
  padding-right: 12;
  padding-bottom: 8;
  padding-left: 12;
  background-color: #0a84ff;
  border-radius: 8;
  color: #ffffff;
  font-size: 13;
  font-weight: 600;
}

.ghost {
  background-color: #78788033;
  color: #1d1d1f;
}

.side-label {
  margin-top: 12;
  color: #6e6e73;
  font-size: 11;
  font-weight: 600;
}

.recent-list {
  flex-grow: 1;
  gap: 4;
}

.recent-empty {
  padding-top: 8;
  padding-bottom: 8;
}

.recent-item {
  padding-top: 8;
  padding-right: 10;
  padding-bottom: 8;
  padding-left: 10;
  border-radius: 8;
  background-color: #00000000;
  color: #1d1d1f;
  font-size: 13;
}

.active {
  background-color: #0a84ff22;
  color: #0071e3;
  font-weight: 600;
}

.side-foot {
  flex-shrink: 0;
  margin-top: 8;
}

.muted {
  color: #6e6e73;
  font-size: 12;
}

.main {
  flex-grow: 1;
  padding: 12;
  gap: 10;
}

.toolbar {
  flex-direction: row;
  align-items: center;
  gap: 6;
  flex-shrink: 0;
}

.tool {
  padding-top: 7;
  padding-right: 12;
  padding-bottom: 7;
  padding-left: 12;
  background-color: #ffffff;
  border-radius: 8;
  border-width: 1;
  border-color: #d0d0d6;
  color: #1d1d1f;
  font-size: 13;
  font-weight: 600;
}

.secondary {
  background-color: #f5f5f7;
  font-weight: 500;
}

.tool-gap {
  width: 8;
  flex-shrink: 0;
}

.path {
  color: #6e6e73;
  font-size: 12;
  flex-grow: 1;
  margin-left: 8;
}

.panes {
  flex-direction: row;
  gap: 10;
  flex-grow: 1;
  width: 100%;
}

.pane {
  width: 50%;
  height: 100%;
  background-color: #ffffff;
  border-radius: 10;
  border-width: 1;
  border-color: #d0d0d6;
  padding: 12;
}

.full {
  width: 100%;
}

.editor {
  width: 100%;
}

.preview {
  gap: 12;
}
</style>
