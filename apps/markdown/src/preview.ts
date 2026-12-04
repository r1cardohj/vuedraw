import { defineComponent, h, type PropType, type VNode } from '@vue/runtime-core'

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

function findCheckbox(node: MdNode): MdNode | undefined {
  if (node.kind === 'taskCheckBox') return node
  for (const child of node.children ?? []) {
    const found = findCheckbox(child)
    if (found) return found
  }
  return undefined
}

function listItemPrefix(node: MdNode, index: number, ordered: boolean, start: number): string {
  const checkbox = findCheckbox(node)
  if (checkbox) return checkbox.checked ? '[x] ' : '[ ] '
  return ordered ? `${start + index}. ` : '• '
}

function renderBlock(node: MdNode, key: number | string): VNode {
  const children = (node.children ?? []).map((child, index) => renderBlock(child, index))
  switch (node.kind) {
    case 'document':
      return h('view', { key, style: { gap: 12 } }, children)
    case 'heading': {
      const sizes = [28, 24, 20, 18, 16, 15]
      const size = sizes[Math.min(Math.max(node.level ?? 1, 1), 6) - 1]
      return h('text', { key, style: { fontSize: size, fontWeight: 700 } }, inlineText(node))
    }
    case 'paragraph':
      return h('text', { key }, inlineText(node))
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
      return h('view', { key, style: { gap: 4, paddingLeft: 16 } }, (node.children ?? []).map((item, index) =>
        h('text', { key: index }, listItemPrefix(item, index, !!node.ordered, node.start ?? 1) + inlineText(item))))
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
