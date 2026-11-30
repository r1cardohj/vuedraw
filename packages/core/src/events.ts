import type {
  HostElement,
  HostKeyEvent,
  HostNode,
  HostPointerEvent,
  LayoutBox,
  RenderFrame,
} from '@vuedraw/renderer-interface'

function findDeepestBox(boxes: LayoutBox[], x: number, y: number): LayoutBox | undefined {
  for (let index = boxes.length - 1; index >= 0; index -= 1) {
    const box = boxes[index]
    if (!box || x < box.x || y < box.y || x > box.x + box.width || y > box.y + box.height) {
      continue
    }
    return findDeepestBox(box.children, x, y) ?? box
  }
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

export function dispatchPointer(frame: RenderFrame, event: HostPointerEvent): void {
  let element = findPointerTarget(frame, event.x, event.y)
  const handlerName = pointerHandlerName(event.type)

  while (element) {
    if (invokeHandler(element, handlerName, event)) return
    element = element.parent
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
