import type {
  AccessibilityAction,
  HostKeyEvent,
  HostPointerEvent,
  HostWheelEvent,
  HostDragEvent,
  LayoutEvent,
  NativeFrameInput,
  NativeTreePatch,
  RenderHost,
} from '@vuedraw/renderer-interface'
import { setReducedMotion } from '@vuedraw/core'

interface NativeBridge {
  requestAnimationFrame(callback: (timestamp: number) => void): number
  setTimeout?(ms: number, callback: () => void): number
  clearTimeout?(id: number): void
  cancelAnimationFrame(id: number): void
  renderTree(frame: string): void
  patchTree(patch: string): void
  setCanvas?(id: number, payload: string): void
  /** Parses an SVG once; returns JSON `{ id, width, height }`. */
  parseSvg?(data: string): string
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
    accessibilityAction(id: number, action: AccessibilityAction, value: string): void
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
  private accessibilityActionHandler: ((id: number, action: AccessibilityAction, value: string) => void) | null = null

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

  patchTree(patch: NativeTreePatch): void {
    globalThis.__vuedrawNative.patchTree(JSON.stringify(patch))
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

  accessibilityAction(id: number, action: AccessibilityAction, value: string): void {
    this.accessibilityActionHandler?.(id, action, value)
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
  // goja exposes no timer API; prefer the native clock, fall back to frames.
  const nativeSetTimeout = globalThis.__vuedrawNative.setTimeout
  const nativeClearTimeout = globalThis.__vuedrawNative.clearTimeout
  if (typeof nativeSetTimeout === 'function' && typeof nativeClearTimeout === 'function') {
    globalThis.setTimeout = ((callback: () => void, ms?: number) =>
      nativeSetTimeout(typeof ms === 'number' ? ms : 0, callback)) as typeof globalThis.setTimeout
    globalThis.clearTimeout = ((id?: number) => {
      if (typeof id === 'number') nativeClearTimeout(id)
    }) as typeof globalThis.clearTimeout
  } else {
    const timers = new Map<number, { due: number | null; callback: () => void }>()
    let nextTimerID = 1
    globalThis.setTimeout ??= ((callback: () => void, ms?: number) => {
      const id = nextTimerID++
      const delay = typeof ms === 'number' && ms > 0 ? ms : 0
      const entry = { due: null as number | null, callback }
      timers.set(id, entry)
      const step = (timestamp: number): void => {
        if (!timers.has(id)) return
        if (entry.due === null) entry.due = timestamp + delay
        if (timestamp >= entry.due) {
          timers.delete(id)
          entry.callback()
        } else {
          globalThis.requestAnimationFrame(step)
        }
      }
      globalThis.requestAnimationFrame(step)
      return id
    }) as typeof globalThis.setTimeout
    globalThis.clearTimeout ??= ((id?: number) => {
      if (typeof id === 'number') timers.delete(id)
    }) as typeof globalThis.clearTimeout
  }
  globalThis.__vuedrawDesktop = {
    dispatchPointer: (type, x, y, targetId, textOffset, clickCount) => host.dispatchPointer(type, x, y, targetId, textOffset, clickCount),
    wheel: (deltaY, x, y, targetId, maxScrollY, scrollTop) => host.wheel(deltaY, x, y, targetId, maxScrollY, scrollTop),
    keyDown: (key, ctrlKey, metaKey, shiftKey) => host.keyDown(key, ctrlKey, metaKey, shiftKey),
    textInput: (text) => host.textInput(text),
    resize: () => host.resize(),
    layout: (id, event) => host.layout(id, event),
    transitionEnd: (id) => host.transitionEnd(id),
    dragEvent: (id, event) => host.dragEvent(id, event),
    accessibilityAction: (id, action, value) => host.accessibilityAction(id, action, value),
  }
  globalThis.console = {
    log: (...values: unknown[]) => globalThis.__vuedrawNative.log('log', values.join(' ')),
    warn: (...values: unknown[]) => globalThis.__vuedrawNative.log('warn', values.join(' ')),
    error: (...values: unknown[]) => globalThis.__vuedrawNative.log('error', values.join(' ')),
  } as Console
  return host
}
