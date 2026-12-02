import type {
  HostElement,
  HostKeyEvent,
  HostNode,
  HostPointerEvent,
  HostText,
  HostWheelEvent,
  RenderFrame,
  RenderHost,
  Size,
  Style,
  TextMetrics,
} from '@vuedraw/renderer-interface'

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

export function text(value: string): HostText {
  return { kind: 'text', text: value, parent: null }
}

export class TestHost implements RenderHost {
  viewport: Size = { width: 320, height: 200 }
  frames: RenderFrame[] = []
  measureTextCalls = 0
  private pointerHandler: ((event: HostPointerEvent) => void) | null = null
  private wheelHandler: ((event: HostWheelEvent) => void) | null = null
  private keyHandler: ((event: HostKeyEvent) => void) | null = null
  private textInputHandler: ((text: string) => void) | null = null
  private resizeHandler: (() => void) | null = null

  getViewport(): Size {
    return { ...this.viewport }
  }

  measureText(value: string, style: Style): TextMetrics {
    this.measureTextCalls += 1
    const fontSize = style.fontSize ?? 16
    return { width: value.length * fontSize / 2, height: fontSize * 1.2 }
  }

  render(frame: RenderFrame): void {
    this.frames.push(frame)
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

  pointer(type: HostPointerEvent['type'], x: number, y: number): void {
    this.pointerHandler?.({ type, x, y })
  }

  click(x: number, y: number): void {
    this.pointer('pointerdown', x, y)
    this.pointer('pointerup', x, y)
    this.pointer('click', x, y)
  }

  wheel(deltaY: number, x: number, y: number): void {
    this.wheelHandler?.({ type: 'wheel', deltaY, x, y })
  }

  keyDown(key: string): void {
    this.keyHandler?.({ type: 'keydown', key })
  }

  textInput(value: string): void {
    this.textInputHandler?.(value)
  }

  resizeTo(width: number, height: number): void {
    this.viewport = { width, height }
    this.resizeHandler?.()
  }
}
