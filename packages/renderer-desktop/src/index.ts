import type {
  HostKeyEvent,
  HostPointerEvent,
  HostWheelEvent,
  RenderFrame,
  RenderHost,
  Size,
  Style,
  TextMetrics,
} from '@vuedraw/renderer-interface'

interface NativeBridge {
  requestAnimationFrame(callback: (timestamp: number) => void): number
  cancelAnimationFrame(id: number): void
  getViewport(): string
  measureText(text: string, fontSize: number, fontWeight: number): string
  render(frame: string): void
  log(level: string, message: string): void
  invoke(method: string, payload: string): Promise<string>
}

declare global {
  var __vuedrawNative: NativeBridge
  var __vuedrawDesktop: {
    dispatchPointer(type: HostPointerEvent['type'], x: number, y: number): void
    wheel(deltaY: number, x: number, y: number): void
    keyDown(key: string): void
    textInput(code: number): void
    resize(): void
  }
}

class DesktopHost implements RenderHost {
  private pointerHandler: ((event: HostPointerEvent) => void) | null = null
  private wheelHandler: ((event: HostWheelEvent) => void) | null = null
  private keyHandler: ((event: HostKeyEvent) => void) | null = null
  private textInputHandler: ((text: string) => void) | null = null
  private resizeHandler: (() => void) | null = null

  getViewport(): Size {
    return JSON.parse(globalThis.__vuedrawNative.getViewport()) as Size
  }

  measureText(text: string, style: Style): TextMetrics {
    return JSON.parse(globalThis.__vuedrawNative.measureText(
      text,
      style.fontSize ?? 16,
      Number(style.fontWeight ?? 400),
    )) as TextMetrics
  }

  render(frame: RenderFrame): void {
    globalThis.__vuedrawNative.render(JSON.stringify({
      viewport: frame.viewport,
      commands: frame.commands,
      caret: frame.caret ?? null,
    }))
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

  dispatchPointer(type: HostPointerEvent['type'], x: number, y: number): void {
    this.pointerHandler?.({ type, x, y })
  }

  wheel(deltaY: number, x: number, y: number): void {
    this.wheelHandler?.({ type: 'wheel', deltaY, x, y })
  }

  keyDown(key: string): void {
    this.keyHandler?.({ type: 'keydown', key })
  }

  textInput(code: number): void {
    this.textInputHandler?.(String.fromCharCode(code))
  }

  resize(): void {
    this.resizeHandler?.()
  }
}

export function createDesktopHost(): RenderHost {
  globalThis.queueMicrotask ??= (callback: () => void) => {
    Promise.resolve().then(callback)
  }
  const host = new DesktopHost()
  globalThis.requestAnimationFrame = (callback) => globalThis.__vuedrawNative.requestAnimationFrame(callback)
  globalThis.cancelAnimationFrame = (id) => globalThis.__vuedrawNative.cancelAnimationFrame(id)
  globalThis.__vuedrawDesktop = {
    dispatchPointer: (type, x, y) => host.dispatchPointer(type, x, y),
    wheel: (deltaY, x, y) => host.wheel(deltaY, x, y),
    keyDown: (key) => host.keyDown(key),
    textInput: (code) => host.textInput(code),
    resize: () => host.resize(),
  }
  globalThis.console = {
    log: (...values: unknown[]) => globalThis.__vuedrawNative.log('log', values.join(' ')),
    warn: (...values: unknown[]) => globalThis.__vuedrawNative.log('warn', values.join(' ')),
    error: (...values: unknown[]) => globalThis.__vuedrawNative.log('error', values.join(' ')),
  } as Console
  return host
}
