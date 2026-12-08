import type {
  HostElement,
  HostNode,
  NativeFrameInput,
  NativeNode,
  NativeNodePatch,
  NativeTreePatch,
  Style,
} from '@vuedraw/renderer-interface'
import { resolveStyle } from './styles'

/** Springs a draggable element's offset to a programmatic target (native). */
export function dragTo(id: number, x: number, y: number): void {
  const bridge = (globalThis as { __vuedrawNative?: { dragTo?(id: number, x: number, y: number): void } }).__vuedrawNative
  bridge?.dragTo?.(id, x, y)
}

function text(node: HostNode): string {
  if (node.kind === 'text') return node.text
  if (node.kind === 'comment') return ''
  return node.children.map(text).join('')
}

function hasHandler(value: unknown): boolean {
  return typeof value === 'function' || Array.isArray(value) && value.some((item) => typeof item === 'function')
}

/** Vue bare attrs compile to ""; treat those as true like HTML boolean attributes. */
export function resolveSelectable(value: unknown): boolean | null {
  if (typeof value === 'boolean') return value
  if (value === '') return true
  return null
}

function toPatch(node: NativeNode): NativeNodePatch {
  const { children: _children, ...rest } = node
  return rest
}

function sameStyle(previous: Style, next: Style): boolean {
  return JSON.stringify(previous) === JSON.stringify(next)
}

function sameOptional(previous: unknown, next: unknown): boolean {
  if (previous === next) return true
  if (previous == null && next == null) return true
  return JSON.stringify(previous) === JSON.stringify(next)
}

function sameNodeFields(previous: NativeNodePatch, next: NativeNodePatch): boolean {
  return previous.type === next.type
    && previous.src === next.src
    && previous.canvas === next.canvas
    && previous.text === next.text
    && previous.value === next.value
    && previous.placeholder === next.placeholder
    && previous.spans === next.spans
    && previous.cursor === next.cursor
    && previous.selectionStart === next.selectionStart
    && previous.selectionEnd === next.selectionEnd
    && previous.selectable === next.selectable
    && previous.scrollTop === next.scrollTop
    && previous.layout === next.layout
    && previous.rangeItemHeight === next.rangeItemHeight
    && previous.rangeOverscan === next.rangeOverscan
    && sameStyle(previous.style, next.style)
    && sameOptional(previous.drag, next.drag)
    && sameOptional(previous.attach, next.attach)
}

function sameChildIds(previous: number[], next: number[]): boolean {
  if (previous.length !== next.length) return false
  for (let index = 0; index < previous.length; index += 1) {
    if (previous[index] !== next[index]) return false
  }
  return true
}

interface FrameIndex {
  nodes: Map<number, NativeNodePatch>
  children: Map<number, number[]>
}

function indexFrame(frame: NativeFrameInput): FrameIndex {
  const nodes = new Map<number, NativeNodePatch>()
  const children = new Map<number, number[]>()
  children.set(0, frame.roots.map((root) => root.id))
  const visit = (node: NativeNode) => {
    nodes.set(node.id, toPatch(node))
    children.set(node.id, node.children.map((child) => child.id))
    node.children.forEach(visit)
  }
  frame.roots.forEach(visit)
  return { nodes, children }
}

export function countNativeNodes(frame: NativeFrameInput): number {
  let count = 0
  const visit = (node: NativeNode) => {
    count += 1
    node.children.forEach(visit)
  }
  frame.roots.forEach(visit)
  return count
}

export function serializeNativeFrame(
  root: HostElement,
  focused: HostElement | null,
  elements: Map<number, HostElement>,
): NativeFrameInput {
  elements.clear()
  const serialize = (element: HostElement): NativeNode => {
    const id = element.id ?? 0
    elements.set(id, element)
    return {
      id,
      type: element.type,
      src: typeof element.props.src === 'string' ? element.props.src : '',
      canvas: typeof element.props.canvas === 'string' ? element.props.canvas : '',
      text: text(element),
      value: typeof element.props.value === 'string' ? element.props.value : '',
      placeholder: typeof element.props.placeholder === 'string' ? element.props.placeholder : '',
      spans: typeof element.props.spans === 'string' ? element.props.spans : '',
      cursor: typeof element.props.cursor === 'number' ? element.props.cursor : 0,
      selectionStart: typeof element.props.selectionStart === 'number' ? element.props.selectionStart : 0,
      selectionEnd: typeof element.props.selectionEnd === 'number' ? element.props.selectionEnd : 0,
      selectable: resolveSelectable(element.props.selectable),
      scrollTop: typeof element.props.scrollTop === 'number' ? element.props.scrollTop : 0,
      style: resolveStyle(element),
      layout: hasHandler(element.props.onLayout),
      rangeItemHeight: typeof element.props.rangeItemHeight === 'number' ? element.props.rangeItemHeight : 0,
      rangeOverscan: typeof element.props.rangeOverscan === 'number' ? element.props.rangeOverscan : 0,
      drag: (element.props.drag ?? undefined) as NativeNode['drag'],
      attach: (element.props.attach ?? undefined) as NativeNode['attach'],
      children: element.children.flatMap((child) => child.kind === 'element' ? [serialize(child)] : []),
    }
  }
  return {
    roots: root.children.flatMap((child) => child.kind === 'element' ? [serialize(child)] : []),
    focusedId: focused?.id ?? 0,
  }
}

/** Diff two frames into a patch, or null when nothing changed. */
export function diffNativeFrame(previous: NativeFrameInput, next: NativeFrameInput): NativeTreePatch | null {
  const before = indexFrame(previous)
  const after = indexFrame(next)
  const upserts: NativeNodePatch[] = []
  const removes: number[] = []
  const children: Record<string, number[]> = {}

  for (const [id, node] of after.nodes) {
    const prior = before.nodes.get(id)
    if (!prior || !sameNodeFields(prior, node)) upserts.push(node)
  }
  for (const id of before.nodes.keys()) {
    if (!after.nodes.has(id)) removes.push(id)
  }
  for (const [parentId, childIds] of after.children) {
    const prior = before.children.get(parentId)
    if (!prior || !sameChildIds(prior, childIds)) {
      // Upserts create nodes with empty children; skip the redundant rebind.
      if (!prior && childIds.length === 0 && !before.nodes.has(parentId)) continue
      children[String(parentId)] = childIds
    }
  }
  // Parents that disappeared still need no children entry; removes cover them.
  // If a surviving parent lost all tracked children vs missing map entry:
  for (const [parentId, childIds] of before.children) {
    if (!after.children.has(parentId) && after.nodes.has(parentId)) {
      if (!sameChildIds(childIds, [])) children[String(parentId)] = []
    }
  }

  if (
    upserts.length === 0
    && removes.length === 0
    && Object.keys(children).length === 0
    && previous.focusedId === next.focusedId
  ) {
    return null
  }
  return { focusedId: next.focusedId, upserts, children, removes }
}

/** Whether a patch is large enough that a full renderTree is cheaper. */
export function shouldFallbackToFullTree(patch: NativeTreePatch, nodeCount: number): boolean {
  const changes = patch.upserts.length + patch.removes.length
  return changes > 200 || (nodeCount > 0 && changes / nodeCount > 0.5)
}

/** Apply a patch onto a frame snapshot (for tests and materializing hosts). */
export function applyNativeTreePatch(frame: NativeFrameInput, patch: NativeTreePatch): NativeFrameInput {
  const nodes = new Map<number, NativeNode>()
  const visit = (node: NativeNode) => {
    nodes.set(node.id, {
      ...toPatch(node),
      children: node.children.map((child) => {
        visit(child)
        return nodes.get(child.id)!
      }),
    })
  }
  frame.roots.forEach(visit)

  for (const upsert of patch.upserts) {
    const existing = nodes.get(upsert.id)
    if (existing) {
      // Mutate in place so parent children arrays keep a live reference.
      const children = existing.children
      Object.assign(existing, upsert)
      existing.children = children
    } else {
      nodes.set(upsert.id, { ...upsert, children: [] })
    }
  }

  const bind = (parentId: number, childIds: number[]): NativeNode[] =>
    childIds.map((id) => {
      const child = nodes.get(id)
      if (!child) throw new Error(`unknown child id ${id}`)
      return child
    })

  for (const [parentKey, childIds] of Object.entries(patch.children)) {
    const parentId = Number(parentKey)
    if (parentId === 0) continue
    const parent = nodes.get(parentId)
    if (!parent) throw new Error(`unknown parent id ${parentId}`)
    parent.children = bind(parentId, childIds)
  }

  for (const id of patch.removes) nodes.delete(id)

  const patchedRoots = patch.children['0']
  const rootIds = patchedRoots !== undefined
    ? patchedRoots
    : frame.roots.map((root) => root.id).filter((id) => nodes.has(id))

  return {
    focusedId: patch.focusedId,
    roots: bind(0, rootIds),
  }
}
