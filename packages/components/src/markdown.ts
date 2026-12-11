import { defineComponent, h, ref, shallowRef, watch, type PropType, type VNode } from '@vue/runtime-core'
import { getOperatingSystemInfo, invoke } from '@vuedraw/native'
import { CheckBox } from './checkbox'
import { highlightSpans } from './highlight'
import { Image } from './image'
import { openURL } from './link'
import { VirtualList } from './virtual-list'

/** Default quiet window before `markdown.parse` (ms). */
export const MARKDOWN_DEFAULT_DEBOUNCE_MS = 100
/** Default minimum top-level block count when `windowing` is enabled. */
export const MARKDOWN_WINDOW_THRESHOLD = 64
/** Estimated top-level block height for first-paint windowing. */
const MARKDOWN_BLOCK_ESTIMATE = 36
/** Matches the master full-tree `gap: 12` between top-level blocks. */
const MARKDOWN_BLOCK_GAP = 12

export interface MdNode {
  kind: string
  signature?: string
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
  strikethrough?: boolean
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
  strikethrough?: boolean
  url?: string
}

// Spans are contiguous [previous end, end) runs in the text engine, so
// every run, plain ones included, must close a span.
function walkInline(node: MdNode, out: { text: string; spans: InlineSpan[]; runes: number }, style: InlineStyle): void {
  if (node.kind === 'text' || node.kind === 'softBreak' || node.kind === 'hardBreak') {
    const piece = node.kind === 'text' ? node.text ?? '' : node.kind === 'softBreak' ? ' ' : '\n'
    if (piece === '') return
    out.text += piece
    out.runes += Array.from(piece).length
    out.spans.push({ end: out.runes, ...style })
    return
  }
  if (node.kind === 'taskCheckBox') return
  const next: InlineStyle = { ...style }
  if (node.kind === 'emphasis') {
    if ((node.level ?? 1) >= 2) next.weight = 700
    else next.italic = true
  }
  if (node.kind === 'strikethrough') next.strikethrough = true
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
      out.runes += Array.from(node.url ?? '').length
      out.spans.push({ end: out.runes, ...next })
      return
    }
  }
  for (const child of node.children ?? []) walkInline(child, out, next)
}

export function inlineContent(node: MdNode): { text: string; spans: InlineSpan[] } {
  const out = { text: '', spans: [] as InlineSpan[], runes: 0 }
  if (node.text) {
    out.text += node.text
    out.runes = Array.from(node.text).length
    out.spans.push({ end: out.runes })
  }
  for (const child of node.children ?? []) walkInline(child, out, {})
  return { text: out.text, spans: out.spans }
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
            h('text', { style: { ...label, flexGrow: 1 } }, language),
            h('button', { style: { ...label, lineHeight: 1.6, padding: 0, paddingTop: 1, paddingBottom: 1, paddingLeft: 6, paddingRight: 6, borderRadius: 6, backgroundColor: '#f6f8fa' }, onClick: copy }, `⧉ ${copied.value ? 'Copied!' : 'Copy'}`),
          ]),
          h('view', { style: { padding: 12, paddingTop: 0, paddingBottom: 8 } }, [
            h('text', { style: { fontSize: 13, color: '#24292f', wrap: true, width: '100%' }, spans: spansProp(highlightSpans(code, language)) }, code),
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

function sameMarkdownNode(left: MdNode, right: MdNode): boolean {
  if (left === right) return true
  if (left.signature && right.signature) return left.signature === right.signature
  return JSON.stringify(left) === JSON.stringify(right)
}

function renderBlock(node: MdNode, key: number | string): VNode {
  switch (node.kind) {
    case 'document':
      return h('view', { key, style: { gap: 12 } }, (node.children ?? []).map((child, index) => renderBlock(child, index)))
    case 'heading': {
      const sizes = [28, 24, 20, 18, 16, 15]
      const size = sizes[Math.min(Math.max(node.level ?? 1, 1), 6) - 1]
      const inline = inlineContent(node)
      return h('text', { key, style: { fontSize: size, fontWeight: 700, wrap: true, width: '100%' }, spans: spansProp(inline.spans), onClick: linkClick(inline.spans) }, inline.text)
    }
    case 'paragraph': {
      const kids = node.children ?? []
      const images = kids.filter((c) => c.kind === 'image')
      if (images.length > 0 && kids.every((c) => c.kind === 'image' || (c.kind === 'text' && (c.text ?? '').trim() === ''))) {
        return h('view', { key, style: { gap: 12 } }, images.map((img, i) => h(ImageBlock, { key: i, node: img })))
      }
      const inline = inlineContent(node)
      return h('text', { key, style: { wrap: true, width: '100%' }, spans: spansProp(inline.spans), onClick: linkClick(inline.spans) }, inline.text)
    }
    case 'codeBlock':
      return h(CodeBlock, { key, node })
    case 'image':
      return h(ImageBlock, { key, node })
    case 'blockquote': {
      const children = (node.children ?? []).map((child, index) => renderBlock(child, index))
      return h('view', { key, style: { flexDirection: 'row', gap: 8 } }, [
        h('view', { style: { width: 3, backgroundColor: '#d1d5db', flexShrink: 0 } }),
        h('view', { style: { gap: 12, flexGrow: 1 } }, children.map((child) =>
          h('view', { style: { color: '#6b7280' } }, [child]))),
      ])
    }
    case 'list':
      return h('view', { key, style: { gap: 4, paddingLeft: 16 } }, (node.children ?? []).map((item, index) => {
        const inline = inlineContent(item)
        const checkbox = findCheckbox(item)
        if (checkbox) {
          return h('view', { key: index, style: { flexDirection: 'row', gap: 8, alignItems: 'center', width: '100%' } }, [
            h(CheckBox, { checked: !!checkbox.checked, disabled: true }),
            h('text', { style: { wrap: true, flexGrow: 1, paddingTop: -taskTextLift.value, paddingBottom: taskTextLift.value }, spans: spansProp(inline.spans), onClick: linkClick(inline.spans) }, inline.text),
          ])
        }
        const prefix = listItemPrefix(item, index, !!node.ordered, node.start ?? 1)
        const offset = Array.from(prefix).length
        const spans = inline.spans.map((span) => ({ ...span, end: span.end + offset }))
        return h('text', { key: index, style: { wrap: true, width: '100%' }, spans: spansProp(spans), onClick: linkClick(spans) }, prefix + inline.text)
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
            h('text', { style: { fontSize: 14, fontWeight: header ? 700 : 400, color: '#24292f', wrap: true, width: '100%' }, spans: spansProp(inline.spans), onClick: linkClick(inline.spans) }, inline.text),
          ])
        }))
      }))
    }
    case 'htmlBlock':
    case 'rawHTML':
      return h('text', { key, style: { fontSize: 14, color: '#6b7280' } }, node.text ?? '')
    default: {
      const children = (node.children ?? []).map((child, index) => renderBlock(child, index))
      if (children.length > 0) return h('view', { key, style: { gap: 12 } }, children)
      return h('text', { key }, inlineText(node))
    }
  }
}

function blockKey(block: MdNode, index: number, occurrence: number): string | number {
  if (block.signature) return `${block.signature}:${occurrence}`
  return index
}

export const Markdown = defineComponent({
  name: 'Markdown',
  props: {
    source: { type: String, default: '' },
    selectable: { type: Boolean, default: true },
    /** Quiet window (ms) before invoking `markdown.parse`. `0` parses on the next frame. */
    debounceMs: { type: Number, default: MARKDOWN_DEFAULT_DEBOUNCE_MS },
    /**
     * Variable-height clip windowing (mygo MadeWhileShown-style). When true and
     * block count ≥ `windowingThreshold`, only viewport (+ overscan) blocks are
     * mounted; the root stays a content-tall `view` so the parent ScrollView scrolls.
     * Default off: measuring + spacer updates still cost more than a flat tree on
     * typical docs (see always-on VirtualList regression).
     */
    windowing: { type: Boolean, default: false },
    /** Min top-level blocks before windowing engages when `windowing` is true. */
    windowingThreshold: { type: Number, default: MARKDOWN_WINDOW_THRESHOLD },
  },
  setup(props) {
    loadTaskTextLift()
    // The parsed tree is replaced wholesale on every parse and only read
    // downstream: deep `ref` reactivity would wrap every node of a large
    // document in a Proxy, and Vue's flush over thousands of proxies dominates
    // the apply in the JS host. `shallowRef` keeps the tree raw.
    const blocks = shallowRef<MdNode[]>([])
    let renderedBlocks: MdNode[] | undefined
    let renderedChildren: VNode[] = []
    let renderedKeys: (string | number)[] = []
    const vnodeByKey = new Map<string | number, VNode>()
    let renderedRoot: VNode | undefined
    let renderedSelectable: boolean | undefined
    let renderedWindowed: boolean | undefined
    let renderedLift = 0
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
    function scheduleTick(): void {
      const wait = Math.max(0, props.debounceMs)
      const remaining = Math.max(0, wait - (Date.now() - lastEdit))
      // Prefer rAF like master; Node tests have no rAF — setTimeout keeps debounceMs.
      if (typeof requestAnimationFrame === 'function') requestAnimationFrame(tick)
      else setTimeout(tick, remaining)
    }
    function tick(): void {
      const wait = Math.max(0, props.debounceMs)
      if (Date.now() - lastEdit < wait) {
        scheduleTick()
        return
      }
      pending = false
      runParse()
    }
    watch(() => props.source, () => {
      lastEdit = Date.now()
      if (pending) return
      pending = true
      scheduleTick()
    }, { immediate: true })
    function assignKeys(next: MdNode[]): (string | number)[] {
      const occurrences = new Map<string, number>()
      return next.map((block, index) => {
        if (block.signature) {
          const occurrence = occurrences.get(block.signature) ?? 0
          occurrences.set(block.signature, occurrence + 1)
          return blockKey(block, index, occurrence)
        }
        return blockKey(block, index, 0)
      })
    }

    function takeSignatureVNode(
      queues: Map<string, VNode[]>,
      signature: string | undefined,
    ): VNode | undefined {
      if (!signature) return undefined
      const queue = queues.get(signature)
      return queue?.shift()
    }

    function rebuildVNodes(next: MdNode[], keys: (string | number)[], reuse: boolean): void {
      const queues = new Map<string, VNode[]>()
      if (reuse) {
        for (const [key, vnode] of vnodeByKey) {
          if (typeof key !== 'string') continue
          const split = key.lastIndexOf(':')
          if (split <= 0) continue
          const signature = key.slice(0, split)
          const siblings = queues.get(signature) ?? []
          siblings.push(vnode)
          queues.set(signature, siblings)
        }
      }
      vnodeByKey.clear()
      const threshold = Math.max(1, props.windowingThreshold)
      const willWindow = props.windowing && next.length >= threshold
      if (willWindow) {
        // Lazy: only seed cache entries we can reuse by signature; slot builds the rest.
        next.forEach((block, index) => {
          const key = keys[index]!
          const previous = takeSignatureVNode(queues, block.signature)
          if (previous) vnodeByKey.set(key, previous)
        })
        renderedChildren = []
        return
      }
      renderedChildren = next.map((block, index) => {
        const key = keys[index]!
        const fromSignature = takeSignatureVNode(queues, block.signature)
        if (fromSignature) {
          vnodeByKey.set(key, fromSignature)
          return fromSignature
        }
        if (
          reuse
          && renderedBlocks?.[index]
          && sameMarkdownNode(renderedBlocks[index]!, block)
          && renderedChildren[index]
        ) {
          vnodeByKey.set(key, renderedChildren[index]!)
          return renderedChildren[index]!
        }
        const vnode = renderBlock(block, key)
        vnodeByKey.set(key, vnode)
        return vnode
      })
    }

    function blockVNode(index: number): VNode | undefined {
      const block = blocks.value[index]
      const key = renderedKeys[index]
      if (!block || key === undefined) return undefined
      const cached = vnodeByKey.get(key)
      if (cached) return cached
      const vnode = renderBlock(block, key)
      vnodeByKey.set(key, vnode)
      return vnode
    }

    return () => {
      const lift = taskTextLift.value
      let rebuilt = false
      if (renderedBlocks !== blocks.value || renderedLift !== lift) {
        const reuse = renderedBlocks !== undefined && renderedLift === lift
        renderedKeys = assignKeys(blocks.value)
        rebuildVNodes(blocks.value, renderedKeys, reuse)
        renderedBlocks = blocks.value
        renderedLift = lift
        rebuilt = true
      }
      const threshold = Math.max(1, props.windowingThreshold)
      const windowed = props.windowing && blocks.value.length >= threshold
      if (
        rebuilt
        || !renderedRoot
        || renderedSelectable !== props.selectable
        || renderedWindowed !== windowed
      ) {
        if (windowed) {
          renderedRoot = h(VirtualList, {
            items: blocks.value,
            itemHeight: MARKDOWN_BLOCK_ESTIMATE,
            itemGap: MARKDOWN_BLOCK_GAP,
            variableHeight: true,
            contentTall: true,
            overscan: 4,
            selectable: props.selectable,
            itemKeys: renderedKeys,
          }, {
            default: ({ index }: { item: MdNode, index: number }) => blockVNode(index),
          })
        } else {
          // Master-identical short-doc tree: flat selectable view + gap.
          // Parent ScrollView (examples/markdown) owns scrolling.
          renderedRoot = h('view', { selectable: props.selectable, style: { gap: MARKDOWN_BLOCK_GAP } }, renderedChildren)
        }
        renderedSelectable = props.selectable
        renderedWindowed = windowed
      }
      return renderedRoot
    }
  },
})
