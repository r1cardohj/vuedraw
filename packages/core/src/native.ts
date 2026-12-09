import type {
  Accessibility,
  AccessibilityRole,
  HostElement,
  NativeFrameInput,
  NativeNode,
  NativeNodePatch,
  NativeTreePatch,
  Style,
} from '@vuedraw/renderer-interface'
import { resolveStyle } from './styles'
import { interactionProp, isFocusable } from './focus'

/** Springs a draggable element's offset to a programmatic target (native). */
export function dragTo(id: number, x: number, y: number): void {
  const bridge = (globalThis as { __vuedrawNative?: { dragTo?(id: number, x: number, y: number): void } }).__vuedrawNative
  bridge?.dragTo?.(id, x, y)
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

function implicitRole(type: string): AccessibilityRole | undefined {
  switch (type) {
    case 'text': return 'text'
    case 'button': return 'button'
    case 'input':
    case 'textarea': return 'textField'
    case 'image': return 'image'
    case 'scrollview': return 'scroll'
  }
  return undefined
}

function resolveAccessibility(element: HostElement): Accessibility | undefined {
  const value = element.props.accessibility
  const metadata = typeof value === 'object' && value !== null && !Array.isArray(value)
    ? value as Accessibility
    : undefined
  const role = metadata?.role ?? implicitRole(element.type)
  const disabled = interactionProp(element, 'disabled')
  const focusable = interactionProp(element, 'focusable')
  const tabStop = interactionProp(element, 'tabStop')
  if (!metadata && !role && disabled === null && focusable === null && tabStop === null) return undefined
  return {
    role,
    label: metadata?.label,
    description: metadata?.description,
    value: metadata?.value,
    hidden: metadata?.hidden,
    disabled: disabled ?? false,
    checked: metadata?.checked,
    expanded: metadata?.expanded,
    focusable: isFocusable(element),
    tabStop: tabStop ?? true,
  }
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
    && sameOptional(previous.accessibility, next.accessibility)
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

export interface NativeSerializationCache {
  versions: WeakMap<HostElement, number>
  nodes: WeakMap<HostElement, { version: number, node: NativeNode }>
}

export function createNativeSerializationCache(): NativeSerializationCache {
  return { versions: new WeakMap(), nodes: new WeakMap() }
}

export function markNativeSerializationDirty(cache: NativeSerializationCache, element: HostElement): void {
  for (let current: HostElement | null = element; current; current = current.parent) {
    cache.versions.set(current, (cache.versions.get(current) ?? 0) + 1)
  }
}

export function clearNativeSerializationCache(cache: NativeSerializationCache): void {
  cache.versions = new WeakMap()
  cache.nodes = new WeakMap()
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
  focusVisible: HostElement | null,
  elements: Map<number, HostElement>,
  cache?: NativeSerializationCache,
): NativeFrameInput {
  if (!cache) elements.clear()
  const serialize = (element: HostElement): NativeNode => {
    const id = element.id ?? 0
    elements.set(id, element)
    const version = cache?.versions.get(element) ?? 0
    const cached = cache?.nodes.get(element)
    if (cached?.version === version) return cached.node
    const children: NativeNode[] = []
    let content = ''
    for (const child of element.children) {
      if (child.kind === 'text') content += child.text
      else if (child.kind === 'element') {
        const serialized = serialize(child)
        children.push(serialized)
        content += serialized.text
      }
    }
    const node: NativeNode = {
      id,
      type: element.type,
      src: typeof element.props.src === 'string' ? element.props.src : '',
      canvas: typeof element.props.canvas === 'string' ? element.props.canvas : '',
      text: content,
      value: typeof element.props.value === 'string' ? element.props.value : '',
      placeholder: typeof element.props.placeholder === 'string' ? element.props.placeholder : '',
      spans: typeof element.props.spans === 'string' ? element.props.spans : '',
      cursor: typeof element.props.cursor === 'number' ? element.props.cursor : 0,
      selectionStart: typeof element.props.selectionStart === 'number' ? element.props.selectionStart : 0,
      selectionEnd: typeof element.props.selectionEnd === 'number' ? element.props.selectionEnd : 0,
      selectable: resolveSelectable(element.props.selectable),
      accessibility: resolveAccessibility(element),
      scrollTop: typeof element.props.scrollTop === 'number' ? element.props.scrollTop : 0,
      style: resolveStyle(element),
      layout: hasHandler(element.props.onLayout),
      rangeItemHeight: typeof element.props.rangeItemHeight === 'number' ? element.props.rangeItemHeight : 0,
      rangeOverscan: typeof element.props.rangeOverscan === 'number' ? element.props.rangeOverscan : 0,
      drag: (element.props.drag ?? undefined) as NativeNode['drag'],
      attach: (element.props.attach ?? undefined) as NativeNode['attach'],
      children,
    }
    cache?.nodes.set(element, { version, node })
    return node
  }
  return {
    roots: root.children.flatMap((child) => child.kind === 'element' ? [serialize(child)] : []),
    focusedId: focused?.id ?? 0,
    focusVisibleId: focusVisible?.id ?? 0,
  }
}

/** Diff two frames into a patch, or null when nothing changed. */
export function diffNativeFrame(previous: NativeFrameInput, next: NativeFrameInput): NativeTreePatch | null {
  const upserts: NativeNodePatch[] = []
  const removes: number[] = []
  const children: Record<string, number[]> = {}

  const removeTree = (node: NativeNode): void => {
    removes.push(node.id)
    node.children.forEach(removeTree)
  }
  const insertTree = (node: NativeNode): void => {
    upserts.push(toPatch(node))
    if (node.children.length > 0) children[String(node.id)] = node.children.map((child) => child.id)
    node.children.forEach(insertTree)
  }
  const visit = (prior: NativeNode, node: NativeNode): void => {
    if (prior === node) return
    if (!sameNodeFields(prior, node)) upserts.push(toPatch(node))
    const previousChildren = new Map(prior.children.map((child) => [child.id, child]))
    const nextIDs = node.children.map((child) => child.id)
    if (!sameChildIds(prior.children.map((child) => child.id), nextIDs)) {
      children[String(node.id)] = nextIDs
    }
    for (const child of node.children) {
      const previousChild = previousChildren.get(child.id)
      if (previousChild) visit(previousChild, child)
      else insertTree(child)
    }
    const nextChildIDs = new Set(nextIDs)
    for (const child of prior.children) {
      if (!nextChildIDs.has(child.id)) removeTree(child)
    }
  }

  const previousRoots = new Map(previous.roots.map((root) => [root.id, root]))
  const nextRootIDs = next.roots.map((root) => root.id)
  if (!sameChildIds(previous.roots.map((root) => root.id), nextRootIDs)) children['0'] = nextRootIDs
  for (const root of next.roots) {
    const previousRoot = previousRoots.get(root.id)
    if (previousRoot) visit(previousRoot, root)
    else insertTree(root)
  }
  const nextRootIDSet = new Set(nextRootIDs)
  for (const root of previous.roots) {
    if (!nextRootIDSet.has(root.id)) removeTree(root)
  }

  if (
    upserts.length === 0
    && removes.length === 0
    && Object.keys(children).length === 0
    && previous.focusedId === next.focusedId
    && (previous.focusVisibleId ?? 0) === (next.focusVisibleId ?? 0)
  ) {
    return null
  }
  return {
    focusedId: next.focusedId,
    ...((previous.focusVisibleId ?? 0) !== (next.focusVisibleId ?? 0)
      ? { focusVisibleId: next.focusVisibleId ?? 0 }
      : {}),
    upserts,
    children,
    removes,
  }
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

  const focusVisibleId = patch.focusVisibleId ?? frame.focusVisibleId
  return {
    focusedId: patch.focusedId,
    ...(focusVisibleId === undefined ? {} : { focusVisibleId }),
    roots: bind(0, rootIds),
  }
}
