import { createRenderer, type App, type Component, type ComponentPublicInstance } from '@vue/runtime-core'
import type {
  HostComment,
  HostElement,
  HostNode,
  HostPointerEvent,
  HostText,
  RenderFrame,
  RenderHost,
} from '@vuedraw/renderer-interface'
import { dispatchPointer } from './events'
import { createFrame } from './layout'
import { onStylesChange } from './styles'

function detach(child: HostNode): void {
  const parent = child.parent
  if (!parent) return
  const index = parent.children.indexOf(child)
  if (index >= 0) parent.children.splice(index, 1)
  child.parent = null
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

  const render = () => {
    if (!mounted) return
    frame = createFrame(root, host)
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
    if (frame) dispatchPointer(frame, event)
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
  app.unmount = () => {
    unmount()
    mounted = false
    unsubscribeStyles()
  }

  return app
}
