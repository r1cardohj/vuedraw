import type { HostElement } from '@vuedraw/renderer-interface'

function booleanProp(value: unknown): boolean | null {
  if (typeof value === 'boolean') return value
  if (value === '') return true
  return null
}

export function isDisabled(element: HostElement): boolean {
  let current: HostElement | null = element
  while (current) {
    if (booleanProp(current.props.disabled) === true) return true
    current = current.parent
  }
  return false
}

export function isFocusable(element: HostElement): boolean {
  if (isDisabled(element)) return false
  const explicit = booleanProp(element.props.focusable)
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

export function tabStops(root: HostElement): HostElement[] {
  const stops: HostElement[] = []
  const visit = (element: HostElement) => {
    if (isDisabled(element)) return
    if (isFocusable(element) && booleanProp(element.props.tabStop) !== false) {
      stops.push(element)
    }
    element.children.forEach((child) => {
      if (child.kind === 'element') visit(child)
    })
  }
  root.children.forEach((child) => {
    if (child.kind === 'element') visit(child)
  })
  return stops
}
