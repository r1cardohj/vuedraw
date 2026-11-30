import type {
  HostElement,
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

function invokeHandler(element: HostElement, event: HostPointerEvent): boolean {
  const handler = element.props.onClick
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

export function dispatchPointer(frame: RenderFrame, event: HostPointerEvent): void {
  const box = findDeepestBox(frame.boxes, event.x, event.y)
  let element = box?.source ?? null

  while (element) {
    if (invokeHandler(element, event)) return
    element = element.parent
  }
}
