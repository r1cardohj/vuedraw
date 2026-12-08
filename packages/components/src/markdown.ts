import { defineComponent, h, ref, watch, type PropType, type VNode } from '@vue/runtime-core'
import { getOperatingSystemInfo, invoke } from '@vuedraw/native'
import { CheckBox } from './checkbox'
import { highlightSpans } from './highlight'
import { Image } from './image'
import { openURL } from './link'

export interface MdNode {
  kind: string
  text?: string
  level?: number
  language?: string
  url?: string
  title?: string
  ordered?: boolean
  start?: number
  tight?: boolean
  checked?: boolean
  alignment?: string
  children?: MdNode[]
}

function inlineText(node: MdNode): string {
  let out = node.text ?? ''
  for (const child of node.children ?? []) {
    if (child.kind === 'softBreak') out += ' '
    else if (child.kind === 'hardBreak') out += '\n'
    else if (child.kind === 'taskCheckBox') continue
    else out += inlineText(child)
  }
  return out
}

export interface InlineSpan {
  end: number
  family?: string
  weight?: number
  italic?: boolean
  color?: string
  background?: string
  backgroundRadius?: number
  paddingX?: number
  underline?: boolean
  url?: string
}

interface InlineStyle {
  family?: string
  weight?: number
  italic?: boolean
  color?: string
  background?: string
  backgroundRadius?: number
  paddingX?: number
  underline?: boolean
  url?: string
}

// Spans are contiguous [previous end, end) runs in the text engine, so
// every run, plain ones included, must close a span.
function walkInline(node: MdNode, out: { text: string; spans: InlineSpan[] }, style: InlineStyle): void {
  if (node.kind === 'text' || node.kind === 'softBreak' || node.kind === 'hardBreak') {
    const piece = node.kind === 'text' ? node.text ?? '' : node.kind === 'softBreak' ? ' ' : '\n'
    if (piece === '') return
    out.text += piece
    out.spans.push({ end: Array.from(out.text).length, ...style })
    return
  }
  if (node.kind === 'taskCheckBox') return
  const next: InlineStyle = { ...style }
  if (node.kind === 'emphasis') {
    if ((node.level ?? 1) >= 2) next.weight = 700
    else next.italic = true
  }
  if (node.kind === 'codeSpan') {
    next.family = 'monospace'
    next.background = '#eff0f1'
    next.backgroundRadius = 6
    next.paddingX = 4
  }
  if (node.kind === 'link' || node.kind === 'autoLink') {
    next.color = '#0969da'
    next.url = node.url
    if (node.kind === 'autoLink') {
      out.text += node.url ?? ''
      out.spans.push({ end: Array.from(out.text).length, ...next })
      return
    }
  }
  for (const child of node.children ?? []) walkInline(child, out, next)
}

export function inlineContent(node: MdNode): { text: string; spans: InlineSpan[] } {
  const out = { text: '', spans: [] as InlineSpan[] }
  if (node.text) {
    out.text += node.text
    out.spans.push({ end: Array.from(out.text).length })
  }
  for (const child of node.children ?? []) walkInline(child, out, {})
  return out
}

function spansProp(spans: InlineSpan[]): string | undefined {
  return spans.length > 0 ? JSON.stringify(spans) : undefined
}

function linkClick(spans: InlineSpan[]): ((event: { textOffset?: number }) => void) | undefined {
  if (!spans.some((s) => s.url)) return undefined
  return (event) => {
    const offset = event.textOffset ?? -1
    if (offset < 0) return
    let from = 0
    for (const s of spans) {
      const start = from
      from = Math.max(s.end, from)
      if (s.url && offset >= start && offset < from) {
        openURL(s.url)
        return
      }
    }
  }
}

const ImageBlock = defineComponent({
  name: 'MdImage',
  props: {
    node: { type: Object as PropType<MdNode>, required: true },
  },
  setup(props) {
    const width = ref(0)
    return () => h('view', { style: { width: '100%' }, onLayout: (event: { width: number }) => { width.value = event.width } }, [
      h(Image, { src: props.node.url ?? '', alt: inlineText(props.node), maxWidth: width.value }),
    ])
  },
})

function findCheckbox(node: MdNode): MdNode | undefined {
  if (node.kind === 'taskCheckBox') return node
  for (const child of node.children ?? []) {
    const found = findCheckbox(child)
    if (found) return found
  }
  return undefined
}

function listItemPrefix(node: MdNode, index: number, ordered: boolean, start: number): string {
  return ordered ? `${start + index}. ` : '• '
}

// 16px Segoe UI ink centers ~3px below the line box center, SF Pro ~1.5
// (internal leading above the caps); canceling paddings move ink, not the box.
const taskTextLift = ref(3)
let liftLoaded: Promise<void> | undefined
function loadTaskTextLift(): void {
  liftLoaded ??= getOperatingSystemInfo()
    .then((info) => {
      if (info.platform === 'darwin') taskTextLift.value = 1.5
    })
    .catch(() => {})
}

const CodeBlock = defineComponent({
  name: 'MdCodeBlock',
  props: {
    node: { type: Object as PropType<MdNode>, required: true },
  },
  setup(props) {
    const copied = ref(false)
    let timer = 0
    function copy(): void {
      invoke('clipboard.write', { text: props.node.text ?? '' }).then(() => {
        copied.value = true
        const start = Date.now()
        cancelAnimationFrame(timer)
        const tick = (): void => {
          if (Date.now() - start < 2000) timer = requestAnimationFrame(tick)
          else copied.value = false
        }
        timer = requestAnimationFrame(tick)
      }).catch(() => {})
    }
    return () => {
      const code = props.node.text ?? ''
      const language = props.node.language ?? ''
      const label = { fontSize: 12, color: '#57606a' }
      return h('view', { style: { width: '100%', backgroundColor: '#d0d7de', borderRadius: 6, padding: 1 } }, [
        h('view', { style: { width: '100%', backgroundColor: '#f6f8fa', borderRadius: 5 } }, [
          h('view', { style: { flexDirection: 'row', alignItems: 'center', gap: 8, padding: 4, paddingLeft: 12, paddingRight: 12, width: '100%' } }, [
            h('text', { selectable: true, style: { ...label, flexGrow: 1 } }, language),
            h('button', { style: { ...label, lineHeight: 1.6, padding: 0, paddingTop: 1, paddingBottom: 1, paddingLeft: 6, paddingRight: 6, borderRadius: 6, backgroundColor: '#f6f8fa' }, onClick: copy }, `⧉ ${copied.value ? 'Copied!' : 'Copy'}`),
          ]),
          h('view', { style: { padding: 12, paddingTop: 0, paddingBottom: 8 } }, [
            h('text', { selectable: true, style: { fontSize: 13, color: '#24292f', wrap: true, width: '100%' }, spans: spansProp(highlightSpans(code, language)) }, code),
          ]),
        ]),
      ])
    }
  },
})

function measureSize(text: string, size: number, weight: number): { width: number; height: number } {
  const native = (globalThis as { __vuedrawNative?: { measureText?: (t: string, s: number, w: number) => string } }).__vuedrawNative
  if (typeof native?.measureText === 'function') {
    try {
      return JSON.parse(native.measureText(text, size, weight)) as { width: number; height: number }
    } catch {
      return { width: Array.from(text).length * size * 0.6, height: size * 1.2 }
    }
  }
  return { width: Array.from(text).length * size * 0.6, height: size * 1.2 }
}

function alignCross(alignment?: string): string | undefined {
  if (alignment === 'right') return 'flex-end'
  if (alignment === 'center') return 'center'
  return undefined
}

function renderBlock(node: MdNode, key: number | string): VNode {
  const children = (node.children ?? []).map((child, index) => renderBlock(child, index))
  switch (node.kind) {
    case 'document':
      return h('view', { key, style: { gap: 12 } }, children)
    case 'heading': {
      const sizes = [28, 24, 20, 18, 16, 15]
      const size = sizes[Math.min(Math.max(node.level ?? 1, 1), 6) - 1]
      const inline = inlineContent(node)
      return h('text', { selectable: true, key, style: { fontSize: size, fontWeight: 700, wrap: true, width: '100%' }, spans: spansProp(inline.spans), onClick: linkClick(inline.spans) }, inline.text)
    }
    case 'paragraph': {
      const kids = node.children ?? []
      const images = kids.filter((c) => c.kind === 'image')
      if (images.length > 0 && kids.every((c) => c.kind === 'image' || (c.kind === 'text' && (c.text ?? '').trim() === ''))) {
        return h('view', { key, style: { gap: 12 } }, images.map((img, i) => h(ImageBlock, { key: i, node: img })))
      }
      const inline = inlineContent(node)
      return h('text', { selectable: true, key, style: { wrap: true, width: '100%' }, spans: spansProp(inline.spans), onClick: linkClick(inline.spans) }, inline.text)
    }
    case 'codeBlock':
      return h(CodeBlock, { key, node })
    case 'image':
      return h(ImageBlock, { key, node })
    case 'blockquote':
      return h('view', { key, style: { flexDirection: 'row', gap: 8 } }, [
        h('view', { style: { width: 3, backgroundColor: '#d1d5db', flexShrink: 0 } }),
        h('view', { style: { gap: 12, flexGrow: 1 } }, children.map((child) =>
          h('view', { style: { color: '#6b7280' } }, [child]))),
      ])
    case 'list':
      return h('view', { key, style: { gap: 4, paddingLeft: 16 } }, (node.children ?? []).map((item, index) => {
        const inline = inlineContent(item)
        const checkbox = findCheckbox(item)
        if (checkbox) {
          return h('view', { key: index, style: { flexDirection: 'row', gap: 8, alignItems: 'center', width: '100%' } }, [
            h(CheckBox, { checked: !!checkbox.checked, disabled: true }),
            h('text', { selectable: true, style: { wrap: true, flexGrow: 1, paddingTop: -taskTextLift.value, paddingBottom: taskTextLift.value }, spans: spansProp(inline.spans), onClick: linkClick(inline.spans) }, inline.text),
          ])
        }
        const prefix = listItemPrefix(item, index, !!node.ordered, node.start ?? 1)
        const offset = Array.from(prefix).length
        const spans = inline.spans.map((span) => ({ ...span, end: span.end + offset }))
        return h('text', { selectable: true, key: index, style: { wrap: true, width: '100%' }, spans: spansProp(spans), onClick: linkClick(spans) }, prefix + inline.text)
      }))
    case 'thematicBreak':
      return h('view', { key, style: { height: 1, backgroundColor: '#e5e7eb' } })
    case 'table': {
      const rows = node.children ?? []
      const widths: number[] = []
      for (const row of rows) {
        const header = row.kind === 'tableHeader'
        ;(row.children ?? []).forEach((cell, ci) => {
          const m = measureSize(inlineText(cell), 14, header ? 700 : 400)
          widths[ci] = Math.max(widths[ci] ?? 0, Math.min(m.width + 25, 320))
        })
      }
      const width = widths.reduce((a, b) => a + b, 0) + 2
      return h('view', { key, style: { width, backgroundColor: '#ffffff', borderRadius: 6, borderWidth: 1, borderColor: '#d0d7de', padding: 1 } }, rows.map((row, ri) => {
        const header = row.kind === 'tableHeader'
        const cells = row.children ?? []
        return h('view', { key: ri, style: { flexDirection: 'row', alignItems: 'stretch', width: '100%', borderTopWidth: ri > 0 ? 1 : 0, paddingTop: ri > 0 ? 1 : 0, borderColor: '#d0d7de' } }, cells.map((cell, ci) => {
          const inline = inlineContent(cell)
          const corner: Record<string, number> = {}
          if (header && ci === 0) corner.borderTopLeftRadius = 5
          if (header && ci === cells.length - 1) corner.borderTopRightRadius = 5
          return h('view', { key: ci, style: { width: widths[ci], padding: 6, paddingLeft: 12, paddingRight: 12, borderLeftWidth: ci > 0 ? 1 : 0, borderColor: '#d0d7de', backgroundColor: header ? '#f6f8fa' : undefined, alignItems: alignCross(cell.alignment), ...corner } }, [
            h('text', { selectable: true, style: { fontSize: 14, fontWeight: header ? 700 : 400, color: '#24292f', wrap: true, width: '100%' }, spans: spansProp(inline.spans), onClick: linkClick(inline.spans) }, inline.text),
          ])
        }))
      }))
    }
    case 'htmlBlock':
    case 'rawHTML':
      return h('text', { selectable: true, key, style: { fontSize: 14, color: '#6b7280' } }, node.text ?? '')
    default:
      if (children.length > 0) return h('view', { key, style: { gap: 12 } }, children)
      return h('text', { selectable: true, key }, inlineText(node))
  }
}

export const Markdown = defineComponent({
  name: 'Markdown',
  props: {
    source: { type: String, default: '' },
  },
  setup(props) {
    loadTaskTextLift()
    const blocks = ref<MdNode[]>([])
    let sequence = 0
    let pending = false
    let lastEdit = 0
    function runParse(): void {
      const id = ++sequence
      invoke<MdNode>('markdown.parse', { source: props.source }).then((root) => {
        if (id === sequence) blocks.value = root.children ?? []
      }).catch((reason: unknown) => {
        console.warn('markdown.parse failed:', reason)
      })
    }
    function tick(): void {
      if (Date.now() - lastEdit < 100) {
        requestAnimationFrame(tick)
        return
      }
      pending = false
      runParse()
    }
    watch(() => props.source, () => {
      lastEdit = Date.now()
      if (pending) return
      pending = true
      try {
        requestAnimationFrame(tick)
      } catch {
        pending = false
        runParse()
      }
    }, { immediate: true })
    return () => h('view', { style: { gap: 12 } }, blocks.value.map((block, index) => renderBlock(block, index)))
  },
})
