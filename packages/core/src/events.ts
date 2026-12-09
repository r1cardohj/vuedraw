import type {
  HostElement,
  HostFocusEvent,
  HostKeyEvent,
  HostNode,
  HostPointerEvent,
  HostWheelEvent,
  HostDragEvent,
  LayoutEvent,
} from '@vuedraw/renderer-interface'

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
    case 'contextmenu': return 'onContextmenu'
  }
}

export function dispatchFocus(element: HostElement, type: HostFocusEvent['type']): void {
  invokeHandler(element, type === 'focus' ? 'onFocus' : 'onBlur', { type, targetId: element.id })
}

export function dispatchNativePointer(element: HostElement | null, event: HostPointerEvent): void {
  const handlerName = pointerHandlerName(event.type)
  let current = element
  while (current) {
    if (invokeHandler(current, handlerName, event)) return
    current = current.parent
  }
}

export function dispatchNativeWheel(element: HostElement | null, event: HostWheelEvent): void {
  let current = element
  while (current) {
    if (invokeHandler(current, 'onWheel', {
      ...event,
      scrollTop: event.scrollTop ?? 0,
      maxScrollY: event.maxScrollY ?? 0,
    })) return
    current = current.parent
  }
}

export function dispatchNativeLayout(element: HostElement | null, event: LayoutEvent): void {
  if (element) invokeHandler(element, 'onLayout', event)
}

export function dispatchTransitionEnd(element: HostElement | null): void {
  if (element) invokeHandler(element, 'onTransitionEnd', { type: 'transitionend' })
}

export function dispatchDrag(element: HostElement | null, event: HostDragEvent): void {
  if (!element) return
  const name = {
    start: 'onDragStart',
    move: 'onDragMove',
    end: 'onDragEnd',
    settle: 'onDragSettle',
  }[event.type]
  invokeHandler(element, name, event)
}

export function dispatchKey(element: HostElement, event: HostKeyEvent): boolean {
  let current: HostNode | null = element
  while (current?.kind === 'element') {
    if (invokeHandler(current, 'onKeydown', event)) return true
    current = current.parent
  }
  return false
}

export function dispatchNativeValue(element: HostElement, value: string): void {
  let current: HostNode | null = element
  while (current?.kind === 'element') {
    if (invokeHandler(current, 'onNativeValue', value)) return
    current = current.parent
  }
}

export function dispatchNativeSelection(element: HostElement, selection: { start: number; end: number }): void {
  let current: HostNode | null = element
  while (current?.kind === 'element') {
    if (invokeHandler(current, 'onNativeSelection', selection)) return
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
