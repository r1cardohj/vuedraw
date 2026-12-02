import { createRenderer, type App, type Component, type ComponentPublicInstance } from '@vue/runtime-core'
import type {
  HostComment,
  HostElement,
  HostNode,
  HostPointerEvent,
  HostText,
  HostWheelEvent,
  RenderFrame,
  RenderHost,
} from '@vuedraw/renderer-interface'
import {
  dispatchKey,
  dispatchPointer,
  dispatchTextInput,
  dispatchWheel,
  findFocusable,
  findPointerTarget,
} from './events'
import { createFrame } from './layout'
import { onStylesChange } from './styles'

function detach(child: HostNode): void {
  const parent = child.parent
  if (!parent) return
  const index = parent.children.indexOf(child)
  if (index >= 0) parent.children.splice(index, 1)
  child.parent = null
}

function isAttached(root: HostElement, element: HostElement): boolean {
  let current: HostElement | null = element
  while (current?.parent) current = current.parent
  return current === root
}

function createVueRenderer(invalidate: () => void) {
  return createRenderer<HostNode, HostElement>({
  createElement(type): HostElement {
    invalidate()
    return {
      kind: 'element',
      type,
      props: {},
      children: [],
      parent: null,
    }
  },
  createText(text): HostText {
    return { kind: 'text', text, parent: null }
  },
  createComment(text): HostComment {
    return { kind: 'comment', text, parent: null }
  },
  setText(node, text) {
    if (node.kind === 'text') node.text = text
    invalidate()
  },
  setElementText(element, text) {
    element.children.forEach((child) => { child.parent = null })
    element.children = []
    if (text) {
      element.children.push({ kind: 'text', text, parent: element })
    }
    invalidate()
  },
  insert(child, parent, anchor) {
    detach(child)
    const anchorIndex = anchor ? parent.children.indexOf(anchor) : -1
    if (anchorIndex >= 0) parent.children.splice(anchorIndex, 0, child)
    else parent.children.push(child)
    child.parent = parent
    invalidate()
  },
  remove(child) {
    detach(child)
    invalidate()
  },
  parentNode(node) {
    return node.parent
  },
  nextSibling(node) {
    if (!node.parent) return null
    const index = node.parent.children.indexOf(node)
    return node.parent.children[index + 1] ?? null
  },
  patchProp(element, key, _previousValue, nextValue) {
    if (nextValue == null) delete element.props[key]
    else element.props[key] = nextValue
    invalidate()
  },
  setScopeId(element, id) {
    element.props[id] = ''
  },
  })
}

export type VuedrawApp = Omit<App<HostElement>, 'mount'> & {
  mount(): ComponentPublicInstance
}

export function createApp(component: Component, host: RenderHost): VuedrawApp {
  const root: HostElement = {
    kind: 'element',
    type: 'root',
    props: {},
    children: [],
    parent: null,
  }
  let mounted = false
  let scheduled = false
  let frame: RenderFrame | null = null
  let focused: HostElement | null = null
  let captured: HostElement | null = null

  const render = () => {
    if (!mounted) return
    if (focused && !isAttached(root, focused)) focused = null
    if (captured && !isAttached(root, captured)) captured = null
    frame = createFrame(root, host, focused)
    host.render(frame)
  }

  const invalidate = () => {
    if (scheduled) return
    scheduled = true
    queueMicrotask(() => {
      scheduled = false
      render()
    })
  }

  const vueApp = createVueRenderer(invalidate).createApp(component)
  const mount = vueApp.mount.bind(vueApp)
  const app = vueApp as VuedrawApp

  host.setPointerHandler((event: HostPointerEvent) => {
    if (!frame) return
    if (event.type === 'pointerdown') {
      captured = findPointerTarget(frame, event.x, event.y)
      focused = findFocusable(captured)
      invalidate()
    }
    if (captured && !isAttached(root, captured)) captured = null
    dispatchPointer(frame, event, captured ?? undefined)
    if (event.type === 'click') captured = null
  })
  host.setWheelHandler((event: HostWheelEvent) => {
    if (frame) dispatchWheel(frame, event)
  })
  host.setKeyHandler((event) => {
    if (focused) dispatchKey(focused, event)
  })
  host.setTextInputHandler((text) => {
    if (focused) dispatchTextInput(focused, text)
  })
  host.setResizeHandler(invalidate)
  const unsubscribeStyles = onStylesChange(invalidate)

  app.mount = () => {
    const instance = mount(root)
    mounted = true
    render()
    return instance
  }

  const unmount = vueApp.unmount.bind(vueApp)
  const context = vueApp._context as typeof vueApp._context & { reload?: () => void }
  context.reload = () => {
    unmount()
    focused = null
    captured = null
    mount(root)
    render()
  }
  app.unmount = () => {
    unmount()
    mounted = false
    focused = null
    captured = null
    unsubscribeStyles()
  }

  return app
}
