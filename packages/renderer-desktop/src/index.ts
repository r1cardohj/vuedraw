import type {
  HostPointerEvent,
  RenderFrame,
  RenderHost,
  Size,
  Style,
  TextMetrics,
} from '@vuedraw/renderer-interface'

interface NativeBridge {
  getViewport(): string
  measureText(text: string, fontSize: number, fontWeight: number): string
  render(frame: string): void
  log(level: string, message: string): void
}

declare global {
  var __vuedrawNative: NativeBridge
  var __vuedrawDesktop: {
    dispatchClick(x: number, y: number): void
    resize(): void
  }
}

class DesktopHost implements RenderHost {
  private pointerHandler: ((event: HostPointerEvent) => void) | null = null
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
    }))
  }

  setPointerHandler(handler: (event: HostPointerEvent) => void): void {
    this.pointerHandler = handler
  }

  setResizeHandler(handler: () => void): void {
    this.resizeHandler = handler
  }

  dispatchClick(x: number, y: number): void {
    this.pointerHandler?.({ type: 'click', x, y })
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
  globalThis.__vuedrawDesktop = {
    dispatchClick: (x, y) => host.dispatchClick(x, y),
    resize: () => host.resize(),
  }
  globalThis.console = {
    log: (...values: unknown[]) => globalThis.__vuedrawNative.log('log', values.join(' ')),
    warn: (...values: unknown[]) => globalThis.__vuedrawNative.log('warn', values.join(' ')),
    error: (...values: unknown[]) => globalThis.__vuedrawNative.log('error', values.join(' ')),
  } as Console
  return host
}
