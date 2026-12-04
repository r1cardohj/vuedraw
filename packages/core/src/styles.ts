import type { HostElement, Style } from '@vuedraw/renderer-interface'

const defaults: Record<string, Style> = {
  view: {
    flexDirection: 'column',
  },
  text: {
    color: '#111827',
    fontSize: 16,
    fontWeight: 400,
  },
  scrollview: {
    flexDirection: 'column',
    overflowY: 'scroll',
  },
  input: {
    backgroundColor: '#ffffff',
    borderRadius: 6,
    color: '#111827',
    fontSize: 16,
    fontWeight: 400,
    paddingTop: 10,
    paddingRight: 12,
    paddingBottom: 10,
    paddingLeft: 12,
  },
  textarea: {
    backgroundColor: '#ffffff',
    borderRadius: 6,
    color: '#111827',
    fontSize: 16,
    fontWeight: 400,
    paddingTop: 10,
    paddingRight: 12,
    paddingBottom: 10,
    paddingLeft: 12,
  },
  button: {
    alignItems: 'center',
    backgroundColor: '#2563eb',
    borderRadius: 8,
    color: '#ffffff',
    fontSize: 16,
    fontWeight: 500,
    paddingTop: 12,
    paddingRight: 20,
    paddingBottom: 12,
    paddingLeft: 20,
  },
}

const registrations = new Map<string, Record<string, Style>>()
const listeners = new Set<() => void>()

export function registerStyles(id: string, styles: Record<string, Style>): () => void {
  registrations.set(id, styles)
  listeners.forEach((listener) => listener())
  return () => registrations.delete(id)
}

export function removeStyles(id: string): void {
  if (!registrations.delete(id)) return
  listeners.forEach((listener) => listener())
}

export function onStylesChange(listener: () => void): () => void {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

export function resolveStyle(element: HostElement): Style {
  const result: Style = { ...defaults[element.type] }
  const classes = typeof element.props.class === 'string'
    ? element.props.class.split(/\s+/).filter(Boolean)
    : []

  for (const styles of registrations.values()) {
    for (const className of classes) {
      Object.assign(result, styles[className])
    }
  }

  if (element.props.style && typeof element.props.style === 'object') {
    Object.assign(result, element.props.style)
  }

  return result
}
