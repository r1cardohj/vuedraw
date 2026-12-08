import type {
  AccessibilityAction,
  HostElement,
  HostKeyEvent,
  HostNode,
  HostPointerEvent,
  HostWheelEvent,
  HostDragEvent,
  LayoutEvent,
  NativeFrameInput,
  NativeNode,
  NativeTreePatch,
  RenderHost,
} from '@vuedraw/renderer-interface'
import { applyNativeTreePatch } from '../src/native'

export function element(
  type: string,
  props: Record<string, unknown> = {},
  children: HostNode[] = [],
): HostElement {
  const node: HostElement = {
    kind: 'element',
    type,
    props,
    children,
    parent: null,
  }
  children.forEach((child) => { child.parent = node })
  return node
}

export function text(value: string): HostNode {
  return { kind: 'text', text: value, parent: null }
}

export function nativeText(frame: NativeFrameInput | undefined): string[] {
  const result: string[] = []
  const visit = (node: NativeNode) => {
    if (node.type === 'input' || node.type === 'textarea') result.push(node.value || node.placeholder)
    else if (node.type === 'text' || node.type === 'button') result.push(node.text)
    node.children.forEach(visit)
  }
  frame?.roots.forEach(visit)
  return result
}

export function findNativeNode(frame: NativeFrameInput | undefined, id: number): NativeNode | undefined {
  const visit = (node: NativeNode): NativeNode | undefined => {
    if (node.id === id) return node
    for (const child of node.children) {
      const found = visit(child)
      if (found) return found
    }
    return undefined
  }
  for (const root of frame?.roots ?? []) {
    const found = visit(root)
    if (found) return found
  }
  return undefined
}

export function findNativeType(frame: NativeFrameInput | undefined, type: string): NativeNode | undefined {
  const visit = (node: NativeNode): NativeNode | undefined => {
    if (node.type === type) return node
    for (const child of node.children) {
      const found = visit(child)
      if (found) return found
    }
    return undefined
  }
  for (const root of frame?.roots ?? []) {
    const found = visit(root)
    if (found) return found
  }
  return undefined
}

export function findNativeText(frame: NativeFrameInput | undefined, value: string): NativeNode | undefined {
  const visit = (node: NativeNode): NativeNode | undefined => {
    if ((node.type === 'input' || node.type === 'textarea') && (node.value || node.placeholder) === value) return node
    if ((node.type === 'text' || node.type === 'button') && node.text === value) return node
    for (const child of node.children) {
      const found = visit(child)
      if (found) return found
    }
    return undefined
  }
  for (const root of frame?.roots ?? []) {
    const found = visit(root)
    if (found) return found
  }
  return undefined
}

export class TestHost implements RenderHost {
  frames: NativeFrameInput[] = []
  patches: NativeTreePatch[] = []
  viewport = { width: 320, height: 200 }
  /** Canvas recordings published out of band, by node id. */
  canvases = new Map<number, string>()

  setCanvas(id: number, payload: string): void {
    if (payload === '') this.canvases.delete(id)
    else this.canvases.set(id, payload)
  }
  private pointerHandler: ((event: HostPointerEvent) => void) | null = null
  private wheelHandler: ((event: HostWheelEvent) => void) | null = null
  private keyHandler: ((event: HostKeyEvent) => void) | null = null
  private textInputHandler: ((text: string) => void) | null = null
  private resizeHandler: (() => void) | null = null
  private layoutHandler: ((id: number, event: LayoutEvent) => void) | null = null
  private transitionEndHandler: ((id: number) => void) | null = null
  private dragEventHandler: ((id: number, event: HostDragEvent) => void) | null = null
  private accessibilityActionHandler: ((id: number, action: AccessibilityAction, value: string) => void) | null = null

  renderTree(frame: NativeFrameInput): void {
    this.frames.push(frame)
  }

  patchTree(patch: NativeTreePatch): void {
    this.patches.push(patch)
    const previous = this.frames.at(-1)
    if (!previous) throw new Error('patchTree called before renderTree')
    this.frames.push(applyNativeTreePatch(previous, patch))
  }

  setPointerHandler(handler: (event: HostPointerEvent) => void): void {
    this.pointerHandler = handler
  }

  setWheelHandler(handler: (event: HostWheelEvent) => void): void {
    this.wheelHandler = handler
  }

  setKeyHandler(handler: (event: HostKeyEvent) => void): void {
    this.keyHandler = handler
  }

  setTextInputHandler(handler: (text: string) => void): void {
    this.textInputHandler = handler
  }

  setResizeHandler(handler: () => void): void {
    this.resizeHandler = handler
  }

  setLayoutHandler(handler: (id: number, event: LayoutEvent) => void): void {
    this.layoutHandler = handler
  }

  setTransitionEndHandler(handler: (id: number) => void): void {
    this.transitionEndHandler = handler
  }

  setDragEventHandler(handler: (id: number, event: HostDragEvent) => void): void {
    this.dragEventHandler = handler
  }

  setAccessibilityActionHandler(handler: (id: number, action: AccessibilityAction, value: string) => void): void {
    this.accessibilityActionHandler = handler
  }

  accessibilityAction(id: number, action: AccessibilityAction, value = ''): void {
    this.accessibilityActionHandler?.(id, action, value)
  }

  dragEvent(id: number, event: HostDragEvent): void {
    this.dragEventHandler?.(id, event)
  }

  transitionEnd(id: number): void {
    this.transitionEndHandler?.(id)
  }

  pointer(type: HostPointerEvent['type'], x: number, y: number, targetId?: number, details: Partial<HostPointerEvent> = {}): void {
    this.pointerHandler?.({ ...details, type, x, y, targetId })
  }

  click(x: number, y: number, targetId?: number): void {
    this.pointer('pointerdown', x, y, targetId)
    this.pointer('pointerup', x, y, targetId)
    this.pointer('click', x, y, targetId)
  }

  clickElement(id: number): void {
    this.click(0, 0, id)
  }

  wheel(deltaY: number, x: number, y: number, targetId?: number, maxScrollY = 0, scrollTop = 0): void {
    this.wheelHandler?.({ type: 'wheel', deltaY, x, y, targetId, maxScrollY, scrollTop })
  }

  wheelElement(id: number, deltaY: number, maxScrollY: number, scrollTop: number): void {
    this.wheel(deltaY, 0, 0, id, maxScrollY, scrollTop)
  }

  keyDown(key: string, modifiers: Partial<HostKeyEvent> = {}): void {
    this.keyHandler?.({
      type: 'keydown',
      key,
      ctrlKey: modifiers.ctrlKey ?? false,
      metaKey: modifiers.metaKey ?? false,
      shiftKey: modifiers.shiftKey ?? false,
    })
  }

  textInput(value: string): void {
    this.textInputHandler?.(value)
  }

  resizeTo(width: number, height: number): void {
    this.viewport = { width, height }
    this.resizeHandler?.()
  }

  layout(id: number, event: LayoutEvent): void {
    this.layoutHandler?.(id, { ...event, id })
  }
}
