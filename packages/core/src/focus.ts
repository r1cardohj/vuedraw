import type { Accessibility, HostElement } from '@vuedraw/renderer-interface'

export function booleanProp(value: unknown): boolean | null {
  if (typeof value === 'boolean') return value
  if (value === '') return true
  return null
}

function accessibility(element: HostElement): Accessibility | undefined {
  const value = element.props.accessibility
  return typeof value === 'object' && value !== null && !Array.isArray(value)
    ? value as Accessibility
    : undefined
}

export function interactionProp(
  element: HostElement,
  key: 'disabled' | 'focusable' | 'tabStop',
): boolean | null {
  return booleanProp(element.props[key]) ?? booleanProp(accessibility(element)?.[key])
}

export function isDisabled(element: HostElement): boolean {
  let current: HostElement | null = element
  while (current) {
    if (interactionProp(current, 'disabled') === true) return true
    current = current.parent
  }
  return false
}

export function isFocusable(element: HostElement): boolean {
  if (isDisabled(element)) return false
  const explicit = interactionProp(element, 'focusable')
  if (explicit !== null) return explicit
  return element.type === 'button' || element.type === 'input' || element.type === 'textarea'
}

export function findFocusable(element: HostElement | null): HostElement | null {
  let current = element
  while (current) {
    if (isFocusable(current)) return current
    current = current.parent
  }
  return null
}

export function contains(root: HostElement, element: HostElement | null): boolean {
  let current = element
  while (current) {
    if (current === root) return true
    current = current.parent
  }
  return false
}

export function dialogScope(root: HostElement): HostElement | null {
  let dialog: HostElement | null = null
  const visit = (element: HostElement) => {
    const accessibility = element.props.accessibility as Accessibility | undefined
    if (accessibility?.role === 'dialog') dialog = element
    element.children.forEach((child) => {
      if (child.kind === 'element') visit(child)
    })
  }
  root.children.forEach((child) => {
    if (child.kind === 'element') visit(child)
  })
  return dialog
}

export function autoFocusTarget(root: HostElement): HostElement | null {
  const scope = dialogScope(root) ?? root
  const visit = (element: HostElement): HostElement | null => {
    if (booleanProp(element.props.autoFocus) === true || booleanProp(element.props.autofocus) === true) return element
    for (const child of element.children) {
      if (child.kind !== 'element') continue
      const target = visit(child)
      if (target) return target
    }
    return null
  }
  return scope === root
    ? root.children.reduce<HostElement | null>((found, child) => found ?? (child.kind === 'element' ? visit(child) : null), null)
    : visit(scope)
}

export function tabStops(root: HostElement): HostElement[] {
  const stops: HostElement[] = []
  const visit = (element: HostElement) => {
    if (isDisabled(element)) return
    if (isFocusable(element) && interactionProp(element, 'tabStop') !== false) {
      stops.push(element)
    }
    element.children.forEach((child) => {
      if (child.kind === 'element') visit(child)
    })
  }
  const scope = dialogScope(root) ?? root
  if (scope === root) {
    root.children.forEach((child) => {
      if (child.kind === 'element') visit(child)
    })
  } else {
    visit(scope)
  }
  return stops
}
