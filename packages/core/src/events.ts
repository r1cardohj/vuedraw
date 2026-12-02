import type {
  HostElement,
  HostKeyEvent,
  HostNode,
  HostPointerEvent,
  HostWheelEvent,
  LayoutBox,
  PointerEvent,
  RenderFrame,
} from '@vuedraw/renderer-interface'
import { scrollbarContains } from './scrollbar'

function findDeepestBox(boxes: LayoutBox[], x: number, y: number): LayoutBox | undefined {
  for (let index = boxes.length - 1; index >= 0; index -= 1) {
    const box = boxes[index]
    if (!box || x < box.x || y < box.y || x > box.x + box.width || y > box.y + box.height) {
      continue
    }
    if (box.scrollbar && scrollbarContains(box.scrollbar, x, y)) {
      return box
    }
    return findDeepestBox(box.children, x, y) ?? box
  }
}

function findBox(boxes: LayoutBox[], element: HostElement): LayoutBox | undefined {
  for (const box of boxes) {
    if (box.source === element) return box
    const found = findBox(box.children, element)
    if (found) return found
  }
  return undefined
}

function invokeHandler(element: HostElement, name: string, event: unknown): boolean {
  const handler = element.props[name]
  if (Array.isArray(handler)) {
    handler.forEach((item) => {
      if (typeof item === 'function') item(event)
    })
    return handler.length > 0
  }
  if (typeof handler === 'function') {
    handler(event)
    return true
  }
  return false
}

function pointerHandlerName(type: HostPointerEvent['type']): string {
  switch (type) {
    case 'pointerdown': return 'onPointerdown'
    case 'pointerup': return 'onPointerup'
    case 'pointermove': return 'onPointermove'
    case 'click': return 'onClick'
  }
}

export function findPointerTarget(frame: RenderFrame, x: number, y: number): HostElement | null {
  return findDeepestBox(frame.boxes, x, y)?.source ?? null
}

export function findFocusable(element: HostElement | null): HostElement | null {
  let current = element
  while (current) {
    if (current.type === 'input') return current
    current = current.parent
  }
  return null
}

export function dispatchPointer(
  frame: RenderFrame,
  event: HostPointerEvent,
  capturedElement?: HostElement,
): void {
  const box = capturedElement ? findBox(frame.boxes, capturedElement) : findDeepestBox(frame.boxes, event.x, event.y)
  let element = box?.source ?? null
  const handlerName = pointerHandlerName(event.type)
  let payload: HostPointerEvent | PointerEvent = event
  if (box?.scrollbar && scrollbarContains(box.scrollbar, event.x, event.y)) {
    const scrollbar = box.scrollbar
    payload = {
      ...event,
      scrollTop: box.scrollTop,
      maxScrollY: box.maxScrollY,
      scrollbar: {
        thumb: event.y >= scrollbar.thumbY && event.y <= scrollbar.thumbY + scrollbar.thumbHeight,
        trackY: scrollbar.y,
        trackHeight: scrollbar.height,
        thumbY: scrollbar.thumbY,
        thumbHeight: scrollbar.thumbHeight,
      },
    }
  }

  while (element) {
    if (invokeHandler(element, handlerName, payload)) return
    element = element.parent
  }
}

export function dispatchWheel(frame: RenderFrame, event: HostWheelEvent): void {
  let box = findDeepestBox(frame.boxes, event.x, event.y)
  while (box) {
    const handled = invokeHandler(box.source, 'onWheel', {
      ...event,
      scrollTop: box.scrollTop,
      maxScrollY: box.maxScrollY,
    })
    if (handled) return
    const parent = box.source.parent
    box = parent ? findBox(frame.boxes, parent) : undefined
  }
}

export function dispatchKey(element: HostElement, event: HostKeyEvent): void {
  let current: HostNode | null = element
  while (current?.kind === 'element') {
    if (invokeHandler(current, 'onKeydown', event)) return
    current = current.parent
  }
}

export function dispatchTextInput(element: HostElement, text: string): void {
  let current: HostNode | null = element
  while (current?.kind === 'element') {
    if (invokeHandler(current, 'onTextinput', text)) return
    current = current.parent
  }
}
