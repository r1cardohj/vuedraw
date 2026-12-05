import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { describe, expect, it, vi } from 'vitest'
import { createApp, ref } from '@vuedraw/core'
import { findNativeType, TestHost } from '../../core/test/helpers'
import { Collapse } from '../src/collapse'
import type { LayoutEvent } from '@vuedraw/renderer-interface'

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

function layoutEvent(height: number): LayoutEvent {
  return { x: 0, y: 0, width: 100, height, scrollTop: 0, maxScrollY: 0 }
}

function mountCollapse(initialOpen: boolean) {
  const host = new TestHost()
  const open = ref(initialOpen)
  const opened = vi.fn()
  const closed = vi.fn()
  const app = createApp(defineComponent({
    setup() {
      return () => h(Collapse, {
        open: open.value,
        duration: 250,
        onOpened: opened,
        onClosed: closed,
      }, () => h('view', { style: { height: 120 } }))
    },
  }), host)
  app.mount()
  return { host, open, opened, closed }
}

describe('Collapse', () => {
  it('keeps content mounted at height 0 while closed', async () => {
    const { host } = mountCollapse(false)
    const wrapper = findNativeType(host.frames.at(-1), 'view')!
    expect(wrapper.style.height).toBe(0)
    expect(wrapper.style.opacity).toBe(0)
    expect(wrapper.style.overflowY).toBe('hidden')
    expect(wrapper.children).toHaveLength(1)
    expect(wrapper.children[0]!.style.flexShrink).toBe(0)
  })

  it('starts at natural height when mounted open, then adopts pixels', async () => {
    const { host } = mountCollapse(true)
    const wrapper = findNativeType(host.frames.at(-1), 'view')!
    expect(wrapper.style.height).toBeUndefined()
    host.layout(wrapper.children[0]!.id, layoutEvent(120))
    await flushRender()
    const measured = findNativeType(host.frames.at(-1), 'view')!
    expect(measured.style.height).toBe(120)
    expect(measured.style.opacity).toBe(1)
  })

  it('animates to the measured height on open and reports opened', async () => {
    const { host, open, opened } = mountCollapse(false)
    const wrapper = findNativeType(host.frames.at(-1), 'view')!
    host.layout(wrapper.children[0]!.id, layoutEvent(120))
    await flushRender()
    open.value = true
    await flushRender()
    const opening = findNativeType(host.frames.at(-1), 'view')!
    expect(opening.style.height).toBe(120)
    expect(opening.style.transition).toBe('height 250ms ease-out 0ms, opacity 250ms ease-out 0ms')
    host.transitionEnd(opening.id)
    expect(opened).toHaveBeenCalledTimes(1)
  })

  it('returns to height 0 on close without unmounting content', async () => {
    const { host, open, closed } = mountCollapse(true)
    const wrapper = findNativeType(host.frames.at(-1), 'view')!
    host.layout(wrapper.children[0]!.id, layoutEvent(120))
    await flushRender()
    open.value = false
    await flushRender()
    const closing = findNativeType(host.frames.at(-1), 'view')!
    expect(closing.style.height).toBe(0)
    expect(closing.children).toHaveLength(1)
    host.transitionEnd(closing.id)
    expect(closed).toHaveBeenCalledTimes(1)
    expect(findNativeType(host.frames.at(-1), 'view')!.children).toHaveLength(1)
  })
})