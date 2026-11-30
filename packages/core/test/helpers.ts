import type {
  HostElement,
  HostNode,
  HostPointerEvent,
  HostText,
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
  private pointerHandler: ((event: HostPointerEvent) => void) | null = null
  private resizeHandler: (() => void) | null = null

  getViewport(): Size {
    return { ...this.viewport }
  }

  measureText(value: string, style: Style): TextMetrics {
    const fontSize = style.fontSize ?? 16
    return { width: value.length * fontSize / 2, height: fontSize * 1.2 }
  }

  render(frame: RenderFrame): void {
    this.frames.push(frame)
  }

  setPointerHandler(handler: (event: HostPointerEvent) => void): void {
    this.pointerHandler = handler
  }

  setResizeHandler(handler: () => void): void {
    this.resizeHandler = handler
  }

  click(x: number, y: number): void {
    this.pointerHandler?.({ type: 'click', x, y })
  }

  resizeTo(width: number, height: number): void {
    this.viewport = { width, height }
    this.resizeHandler?.()
  }
}
