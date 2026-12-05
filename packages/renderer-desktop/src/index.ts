import type {
  HostKeyEvent,
  HostPointerEvent,
  HostWheelEvent,
  HostDragEvent,
  LayoutEvent,
  NativeFrameInput,
  RenderHost,
} from '@vuedraw/renderer-interface'
import { setReducedMotion } from '@vuedraw/core'

interface NativeBridge {
  requestAnimationFrame(callback: (timestamp: number) => void): number
  cancelAnimationFrame(id: number): void
  renderTree(frame: string): void
  graphemeBoundaries(value: string): string
  log(level: string, message: string): void
  invoke(method: string, payload: string): Promise<string>
  reduceMotion?(): boolean
}

declare global {
  var __vuedrawNative: NativeBridge
  var __vuedrawDesktop: {
    dispatchPointer(type: HostPointerEvent['type'], x: number, y: number, targetId?: number, textOffset?: number, clickCount?: number): void
    wheel(deltaY: number, x: number, y: number, targetId?: number, maxScrollY?: number, scrollTop?: number): void
    keyDown(key: string, ctrlKey: boolean, metaKey: boolean, shiftKey: boolean): void
    textInput(text: string): void
    resize(): void
    layout(id: number, event: string): void
    transitionEnd(id: number): void
    dragEvent(id: number, event: string): void
  }
}

class DesktopHost implements RenderHost {
  private pointerHandler: ((event: HostPointerEvent) => void) | null = null
  private wheelHandler: ((event: HostWheelEvent) => void) | null = null
  private keyHandler: ((event: HostKeyEvent) => void) | null = null
  private textInputHandler: ((text: string) => void) | null = null
  private resizeHandler: (() => void) | null = null
  private layoutHandler: ((id: number, event: LayoutEvent) => void) | null = null
  private transitionEndHandler: ((id: number) => void) | null = null
  private dragEventHandler: ((id: number, event: HostDragEvent) => void) | null = null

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

  renderTree(frame: NativeFrameInput): void {
    globalThis.__vuedrawNative.renderTree(JSON.stringify(frame))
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

  dispatchPointer(type: HostPointerEvent['type'], x: number, y: number, targetId?: number, textOffset?: number, clickCount?: number): void {
    this.pointerHandler?.({
      type,
      x,
      y,
      targetId,
      textOffset: textOffset !== undefined && textOffset >= 0 ? textOffset : undefined,
      clickCount,
    })
  }

  wheel(deltaY: number, x: number, y: number, targetId?: number, maxScrollY?: number, scrollTop?: number): void {
    this.wheelHandler?.({ type: 'wheel', deltaY, x, y, targetId, maxScrollY, scrollTop })
  }

  keyDown(key: string, ctrlKey: boolean, metaKey: boolean, shiftKey: boolean): void {
    this.keyHandler?.({ type: 'keydown', key, ctrlKey, metaKey, shiftKey })
  }

  textInput(text: string): void {
    this.textInputHandler?.(text)
  }

  resize(): void {
    this.resizeHandler?.()
  }

  layout(id: number, event: string): void {
    this.layoutHandler?.(id, JSON.parse(event) as LayoutEvent)
  }

  transitionEnd(id: number): void {
    this.transitionEndHandler?.(id)
  }

  dragEvent(id: number, event: string): void {
    this.dragEventHandler?.(id, JSON.parse(event) as HostDragEvent)
  }
}

export function createDesktopHost(): RenderHost {
  globalThis.queueMicrotask ??= (callback: () => void) => {
    Promise.resolve().then(callback)
  }
  const host = new DesktopHost()
  const reduceMotion = globalThis.__vuedrawNative.reduceMotion
  setReducedMotion(typeof reduceMotion === 'function' ? reduceMotion() : false)
  globalThis.requestAnimationFrame = (callback) => globalThis.__vuedrawNative.requestAnimationFrame(callback)
  globalThis.cancelAnimationFrame = (id) => globalThis.__vuedrawNative.cancelAnimationFrame(id)
  globalThis.__vuedrawDesktop = {
    dispatchPointer: (type, x, y, targetId, textOffset, clickCount) => host.dispatchPointer(type, x, y, targetId, textOffset, clickCount),
    wheel: (deltaY, x, y, targetId, maxScrollY, scrollTop) => host.wheel(deltaY, x, y, targetId, maxScrollY, scrollTop),
    keyDown: (key, ctrlKey, metaKey, shiftKey) => host.keyDown(key, ctrlKey, metaKey, shiftKey),
    textInput: (text) => host.textInput(text),
    resize: () => host.resize(),
    layout: (id, event) => host.layout(id, event),
    transitionEnd: (id) => host.transitionEnd(id),
    dragEvent: (id, event) => host.dragEvent(id, event),
  }
  globalThis.console = {
    log: (...values: unknown[]) => globalThis.__vuedrawNative.log('log', values.join(' ')),
    warn: (...values: unknown[]) => globalThis.__vuedrawNative.log('warn', values.join(' ')),
    error: (...values: unknown[]) => globalThis.__vuedrawNative.log('error', values.join(' ')),
  } as Console
  return host
}
