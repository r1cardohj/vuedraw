import type {
  HostElement,
  HostNode,
  NativeFrameInput,
  NativeNode,
} from '@vuedraw/renderer-interface'
import { resolveStyle } from './styles'

/** Springs a draggable element's offset to a programmatic target (native). */
export function dragTo(id: number, x: number, y: number): void {
  const bridge = (globalThis as { __vuedrawNative?: { dragTo?(id: number, x: number, y: number): void } }).__vuedrawNative
  bridge?.dragTo?.(id, x, y)
}

function text(node: HostNode): string {
  if (node.kind === 'text') return node.text
  if (node.kind === 'comment') return ''
  return node.children.map(text).join('')
}

function hasHandler(value: unknown): boolean {
  return typeof value === 'function' || Array.isArray(value) && value.some((item) => typeof item === 'function')
}

export function serializeNativeFrame(
  root: HostElement,
  focused: HostElement | null,
  elements: Map<number, HostElement>,
): NativeFrameInput {
  elements.clear()
  const serialize = (element: HostElement): NativeNode => {
    const id = element.id ?? 0
    elements.set(id, element)
    return {
      id,
      type: element.type,
      src: typeof element.props.src === 'string' ? element.props.src : '',
      canvas: typeof element.props.canvas === 'string' ? element.props.canvas : '',
      text: text(element),
      value: typeof element.props.value === 'string' ? element.props.value : '',
      placeholder: typeof element.props.placeholder === 'string' ? element.props.placeholder : '',
      spans: typeof element.props.spans === 'string' ? element.props.spans : '',
      cursor: typeof element.props.cursor === 'number' ? element.props.cursor : 0,
      selectionStart: typeof element.props.selectionStart === 'number' ? element.props.selectionStart : 0,
      selectionEnd: typeof element.props.selectionEnd === 'number' ? element.props.selectionEnd : 0,
      scrollTop: typeof element.props.scrollTop === 'number' ? element.props.scrollTop : 0,
      style: resolveStyle(element),
      layout: hasHandler(element.props.onLayout),
      rangeItemHeight: typeof element.props.rangeItemHeight === 'number' ? element.props.rangeItemHeight : 0,
      rangeOverscan: typeof element.props.rangeOverscan === 'number' ? element.props.rangeOverscan : 0,
      drag: (element.props.drag ?? undefined) as NativeNode['drag'],
      attach: (element.props.attach ?? undefined) as NativeNode['attach'],
      children: element.children.flatMap((child) => child.kind === 'element' ? [serialize(child)] : []),
    }
  }
  return {
    roots: root.children.flatMap((child) => child.kind === 'element' ? [serialize(child)] : []),
    focusedId: focused?.id ?? 0,
  }
}
