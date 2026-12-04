import { defineComponent, h, type PropType, type VNode } from '@vue/runtime-core'
import { CheckBox } from '@vuedraw/components'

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
}

interface InlineStyle {
  family?: string
  weight?: number
  italic?: boolean
}

function walkInline(node: MdNode, out: { text: string; spans: InlineSpan[] }, style: InlineStyle): void {
  if (node.kind === 'text') {
    out.text += node.text ?? ''
    return
  }
  if (node.kind === 'softBreak') {
    out.text += ' '
    return
  }
  if (node.kind === 'hardBreak') {
    out.text += '\n'
    return
  }
  if (node.kind === 'taskCheckBox') return
  const next: InlineStyle = { ...style }
  if (node.kind === 'emphasis') {
    if ((node.level ?? 1) >= 2) next.weight = 700
    else next.italic = true
  }
  if (node.kind === 'codeSpan') next.family = 'monospace'
  for (const child of node.children ?? []) walkInline(child, out, next)
  if (node.kind === 'emphasis' || node.kind === 'codeSpan') {
    out.spans.push({ end: Array.from(out.text).length, ...next })
  }
}

export function inlineContent(node: MdNode): { text: string; spans: InlineSpan[] } {
  const out = { text: '', spans: [] as InlineSpan[] }
  out.text += node.text ?? ''
  for (const child of node.children ?? []) walkInline(child, out, {})
  return out
}

function spansProp(spans: InlineSpan[]): string | undefined {
  return spans.length > 0 ? JSON.stringify(spans) : undefined
}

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

// 16px Segoe UI ink centers ~3px below the line box center (internal
// leading above the caps); canceling paddings move ink, not the box.
const taskTextLift = 3

function renderBlock(node: MdNode, key: number | string): VNode {
  const children = (node.children ?? []).map((child, index) => renderBlock(child, index))
  switch (node.kind) {
    case 'document':
      return h('view', { key, style: { gap: 12 } }, children)
    case 'heading': {
      const sizes = [28, 24, 20, 18, 16, 15]
      const size = sizes[Math.min(Math.max(node.level ?? 1, 1), 6) - 1]
      const inline = inlineContent(node)
      return h('text', { key, style: { fontSize: size, fontWeight: 700, wrap: true, width: '100%' }, spans: spansProp(inline.spans) }, inline.text)
    }
    case 'paragraph': {
      const inline = inlineContent(node)
      return h('text', { key, style: { wrap: true, width: '100%' }, spans: spansProp(inline.spans) }, inline.text)
    }
    case 'codeBlock':
      return h('view', {
        key,
        style: { width: '100%', backgroundColor: '#f3f4f6', borderRadius: 4, padding: 8 },
      }, [h('text', { style: { fontSize: 14 } }, node.text ?? '')])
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
            h('text', { style: { wrap: true, flexGrow: 1, paddingTop: -taskTextLift, paddingBottom: taskTextLift }, spans: spansProp(inline.spans) }, inline.text),
          ])
        }
        const prefix = listItemPrefix(item, index, !!node.ordered, node.start ?? 1)
        const offset = Array.from(prefix).length
        const spans = inline.spans.map((span) => ({ ...span, end: span.end + offset }))
        return h('text', { key: index, style: { wrap: true, width: '100%' }, spans: spansProp(spans) }, prefix + inline.text)
      }))
    case 'thematicBreak':
      return h('view', { key, style: { height: 1, backgroundColor: '#e5e7eb' } })
    case 'table':
      return h('view', { key, style: { gap: 2 } }, (node.children ?? []).map((row, index) =>
        h('text', { key: index, style: { fontSize: 14 } },
          (row.children ?? []).map((cell) => inlineText(cell)).join('  |  '))))
    case 'htmlBlock':
    case 'rawHTML':
      return h('text', { key, style: { fontSize: 14, color: '#6b7280' } }, node.text ?? '')
    default:
      if (children.length > 0) return h('view', { key, style: { gap: 12 } }, children)
      return h('text', { key }, inlineText(node))
  }
}

export const MdBlock = defineComponent({
  name: 'MdBlock',
  props: {
    node: { type: Object as PropType<MdNode>, required: true },
  },
  setup(props) {
    return () => renderBlock(props.node, props.node.kind)
  },
})
