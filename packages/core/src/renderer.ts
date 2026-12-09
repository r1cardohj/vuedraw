import { createRenderer, type App, type Component, type ComponentPublicInstance } from '@vue/runtime-core'
import type {
  HostComment,
  HostElement,
  HostNode,
  HostPointerEvent,
  HostText,
  HostWheelEvent,
  NativeFrameInput,
  RenderHost,
} from '@vuedraw/renderer-interface'
import {
  dispatchKey,
  dispatchNativeLayout,
  dispatchNativePointer,
  dispatchNativeSelection,
  dispatchNativeValue,
  dispatchNativeWheel,
  dispatchTextInput,
  dispatchTransitionEnd,
  dispatchDrag,
  dispatchFocus,
} from './events'
import { autoFocusTarget, contains, dialogScope, findFocusable, isDisabled, isFocusable, tabStops } from './focus'
import {
  clearNativeSerializationCache,
  countNativeNodes,
  createNativeSerializationCache,
  diffNativeFrame,
  markNativeSerializationDirty,
  serializeNativeFrame,
  shouldFallbackToFullTree,
} from './native'
import { onStylesChange } from './styles'
import { updatePointer } from './pointer'
import { dispatchGlobalKey } from './keys'

let nextHostElementID = 1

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

function createVueRenderer(
  invalidate: (element?: HostElement) => void,
  forget: (element: HostElement) => void,
  focus: (element: HostElement) => void,
  blur: (element: HostElement) => void,
) {
  return createRenderer<HostNode, HostElement>({
  createElement(type): HostElement {
    invalidate()
    const element: HostElement = {
      id: nextHostElementID++,
      kind: 'element',
      type,
      props: {},
      children: [],
      parent: null,
    }
    element.focus = () => { focus(element) }
    element.blur = () => { blur(element) }
    return element
  },
  createText(text): HostText {
    return { kind: 'text', text, parent: null }
  },
  createComment(text): HostComment {
    return { kind: 'comment', text, parent: null }
  },
  setText(node, text) {
    if (node.kind === 'text') node.text = text
    invalidate(node.parent ?? undefined)
  },
  setElementText(element, text) {
    element.children.forEach((child) => {
      if (child.kind === 'element') forget(child)
      child.parent = null
    })
    element.children = []
    if (text) {
      element.children.push({ kind: 'text', text, parent: element })
    }
    invalidate(element)
  },
  insert(child, parent, anchor) {
    detach(child)
    const anchorIndex = anchor ? parent.children.indexOf(anchor) : -1
    if (anchorIndex >= 0) parent.children.splice(anchorIndex, 0, child)
    else parent.children.push(child)
    child.parent = parent
    invalidate(parent)
  },
  remove(child) {
    const parent = child.parent
    if (child.kind === 'element') forget(child)
    detach(child)
    invalidate(parent ?? undefined)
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
    invalidate(element)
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
    id: nextHostElementID++,
    kind: 'element',
    type: 'root',
    props: {},
    children: [],
    parent: null,
  }
  let mounted = false
  let scheduled = false
  let focused: HostElement | null = null
  let focusVisible = false
  let activeDialog: HostElement | null = null
  let focusBeforeDialog: HostElement | null = null
  let captured: HostElement | null = null
  let lastFrame: NativeFrameInput | null = null
  let forceFullTree = true
  const nativeElements = new Map<number, HostElement>()
  const serializationCache = createNativeSerializationCache()
  const autoFocused = new WeakSet<HostElement>()

  const setFocused = (next: HostElement | null, visible: boolean) => {
    const nextVisible = next !== null && visible
    if (focused === next) {
      if (focusVisible !== nextVisible) {
        focusVisible = nextVisible
        invalidate()
      }
      return
    }
    const previous = focused
    focused = next
    focusVisible = nextVisible
    if (previous) dispatchFocus(previous, 'blur')
    if (focused) dispatchFocus(focused, 'focus')
    invalidate()
  }

  const requestFocus = (element: HostElement): boolean => {
    if (!mounted || !isAttached(root, element) || !isFocusable(element)) return false
    if (activeDialog && !contains(activeDialog, element)) return false
    setFocused(element, focusVisible)
    return true
  }

  const moveFocus = (backwards: boolean) => {
    const stops = tabStops(root)
    if (stops.length === 0) {
      setFocused(null, false)
      return
    }
    const current = focused ? stops.indexOf(focused) : -1
    const offset = backwards ? -1 : 1
    const start = current < 0 ? (backwards ? 0 : -1) : current
    setFocused(stops[(start + offset + stops.length) % stops.length] ?? null, true)
  }

  const render = () => {
    if (!mounted) return
    const nextDialog = dialogScope(root)
    if (nextDialog !== activeDialog) {
      if (nextDialog) {
        if (!activeDialog) focusBeforeDialog = focused
        activeDialog = nextDialog
        setFocused(tabStops(root)[0] ?? findFocusable(nextDialog), focusVisible)
      } else {
        activeDialog = null
        const restore = focusBeforeDialog && isAttached(root, focusBeforeDialog) && isFocusable(focusBeforeDialog)
          ? focusBeforeDialog
          : null
        focusBeforeDialog = null
        setFocused(restore, focusVisible)
      }
    } else if (activeDialog && (!focused || !contains(activeDialog, focused))) {
      setFocused(tabStops(root)[0] ?? findFocusable(activeDialog), focusVisible)
    }
    const autoFocus = autoFocusTarget(root)
    if (autoFocus && !autoFocused.has(autoFocus) && requestFocus(autoFocus)) {
      autoFocused.add(autoFocus)
    }
    if (focused && (!isAttached(root, focused) || !isFocusable(focused))) {
      focused = null
      focusVisible = false
    }
    if (captured && !isAttached(root, captured)) captured = null
    const frame = serializeNativeFrame(root, focused, focusVisible ? focused : null, nativeElements, serializationCache)
    if (forceFullTree || !lastFrame) {
      host.renderTree(frame)
      forceFullTree = false
    } else {
      const patch = diffNativeFrame(lastFrame, frame)
      if (!patch) {
        lastFrame = frame
        return
      }
      if (shouldFallbackToFullTree(patch, countNativeNodes(frame))) {
        host.renderTree(frame)
      } else {
        host.patchTree(patch)
      }
    }
    lastFrame = frame
  }

  const invalidate = (element?: HostElement) => {
    if (element) markNativeSerializationDirty(serializationCache, element)
    if (scheduled) return
    scheduled = true
    queueMicrotask(() => {
      scheduled = false
      render()
    })
  }

  const forget = (element: HostElement): void => {
    nativeElements.delete(element.id ?? 0)
    for (const child of element.children) {
      if (child.kind === 'element') forget(child)
    }
  }
  const vueApp = createVueRenderer(
    invalidate,
    forget,
    (element) => { requestFocus(element) },
    (element) => {
      if (focused === element) setFocused(null, focusVisible)
    },
  ).createApp(component)
  const mount = vueApp.mount.bind(vueApp)
  const app = vueApp as VuedrawApp

  host.setPointerHandler((event: HostPointerEvent) => {
    const target = nativeElements.get(event.targetId ?? 0) ?? null
    const path: number[] = []
    for (let node = target; node; node = node.parent) {
      if (node.id != null) path.push(node.id)
    }
    updatePointer(event, path)
    if (event.type === 'pointerdown') {
      captured = target
      if (!activeDialog || contains(activeDialog, target)) {
        setFocused(findFocusable(captured), false)
      }
    }
    if (captured && !isAttached(root, captured)) captured = null
    dispatchNativePointer(captured ?? target, event)
    if (event.type === 'click') captured = null
  })
  host.setWheelHandler((event: HostWheelEvent) => {
    dispatchNativeWheel(nativeElements.get(event.targetId ?? 0) ?? null, event)
  })
  host.setKeyHandler((event) => {
    if (event.key === 'Tab' && !event.ctrlKey && !event.metaKey) {
      // TextArea soft-indent (markdown) consumes Tab; other controls use focus traversal.
      // Cannot dispatchKey-first for all nodes: any onKeydown would swallow Tab (invokeHandler).
      if (focused?.type === 'textarea' && !isDisabled(focused)) {
        dispatchKey(focused, event)
        return
      }
      moveFocus(event.shiftKey)
      return
    }
    if (focused && dispatchKey(focused, event)) return
    dispatchGlobalKey(event)
  })
  host.setTextInputHandler((text) => {
    if (focused) dispatchTextInput(focused, text)
  })
  host.setResizeHandler(invalidate)
  host.setLayoutHandler((id, event) => {
    dispatchNativeLayout(nativeElements.get(id) ?? null, event)
  })
  host.setTransitionEndHandler((id) => {
    dispatchTransitionEnd(nativeElements.get(id) ?? null)
  })
  host.setDragEventHandler((id, event) => {
    dispatchDrag(nativeElements.get(id) ?? null, event)
  })
  host.setAccessibilityActionHandler((id, action, value) => {
    const element = nativeElements.get(id)
    if (!element || isDisabled(element)) return
    if (action === 'focus') {
      element.focus?.()
    } else if (action === 'press') {
      element.focus?.()
      dispatchNativePointer(element, { type: 'click', x: 0, y: 0, targetId: id })
    } else if (action === 'setValue') {
      element.focus?.()
      dispatchNativeValue(element, value)
    } else if (action === 'selectText') {
      const selection = JSON.parse(value) as { start: number; end: number }
      element.focus?.()
      dispatchNativeSelection(element, selection)
    }
  })
  const unsubscribeStyles = onStylesChange(() => {
    clearNativeSerializationCache(serializationCache)
    invalidate()
  })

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
    lastFrame = null
    forceFullTree = true
    mount(root)
    render()
  }
  app.unmount = () => {
    unmount()
    mounted = false
    focused = null
    captured = null
    lastFrame = null
    forceFullTree = true
    unsubscribeStyles()
  }

  return app
}
