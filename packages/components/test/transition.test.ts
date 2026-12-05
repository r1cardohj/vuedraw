import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, ref } from '@vuedraw/core'
import { findNativeType, TestHost } from '../../core/test/helpers'
import { VTransition } from '../src/transition'

let queue: Map<number, (timestamp: number) => void>
let nextFrameID: number

function frame(timestamp: number): void {
  const callbacks = [...queue.values()]
  queue.clear()
  callbacks.forEach((callback) => callback(timestamp))
}

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

function mountTransition(initial: boolean) {
  const host = new TestHost()
  const show = ref(initial)
  const app = createApp(defineComponent({
    setup() {
      return () => h(VTransition, { show: show.value, duration: 200 }, () =>
        h('view', { style: { width: 100, height: 40 } }),
      )
    },
  }), host)
  app.mount()
  return { host, show }
}

beforeEach(() => {
  queue = new Map()
  nextFrameID = 1
  vi.stubGlobal('requestAnimationFrame', (callback: (timestamp: number) => void) => {
    const id = nextFrameID++
    queue.set(id, callback)
    return id
  })
  vi.stubGlobal('cancelAnimationFrame', (id: number) => { queue.delete(id) })
})

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('VTransition', () => {
  it('renders nothing while hidden', () => {
    const { host } = mountTransition(false)
    expect(host.frames.at(-1)?.roots).toEqual([])
  })

  it('enters from the pose and animates to the target', async () => {
    const { host, show } = mountTransition(false)
    show.value = true
    await flushRender()
    const entering = findNativeType(host.frames.at(-1), 'view')
    expect(entering).toBeDefined()
    expect(entering!.style.opacity).toBe(0)
    expect(entering!.style.transition).toBe('all 200ms ease-out')
    frame(0)
    await flushRender()
    const shown = findNativeType(host.frames.at(-1), 'view')
    expect(shown!.style.opacity).toBe(1)
  })

  it('keeps the element mounted through leave until transitionend', async () => {
    const { host, show } = mountTransition(true)
    const child = findNativeType(host.frames.at(-1), 'view')!
    show.value = false
    await flushRender()
    const leaving = findNativeType(host.frames.at(-1), 'view')
    expect(leaving).toBeDefined()
    expect(leaving!.style.opacity).toBe(0)
    host.transitionEnd(child.id)
    await flushRender()
    expect(host.frames.at(-1)?.roots).toEqual([])
  })

  it('cancels the leave when reopened mid-flight', async () => {
    const { host, show } = mountTransition(true)
    const child = findNativeType(host.frames.at(-1), 'view')!
    show.value = false
    await flushRender()
    show.value = true
    await flushRender()
    const resumed = findNativeType(host.frames.at(-1), 'view')
    expect(resumed).toBeDefined()
    expect(resumed!.style.opacity).toBe(1)
    host.transitionEnd(child.id)
    await flushRender()
    expect(findNativeType(host.frames.at(-1), 'view')).toBeDefined()
  })

  it('merges the child style and preserves its transitionend handler', async () => {
    const host = new TestHost()
    const show = ref(true)
    const ended = vi.fn()
    const app = createApp(defineComponent({
      setup() {
        return () => h(VTransition, { show: show.value }, () =>
          h('view', { style: { width: 100, backgroundColor: '#ff0000' }, onTransitionEnd: ended }),
        )
      },
    }), host)
    app.mount()
    const child = findNativeType(host.frames.at(-1), 'view')!
    expect(child.style.width).toBe(100)
    expect(child.style.backgroundColor).toBe('#ff0000')
    expect(child.style.opacity).toBe(1)
    show.value = false
    await flushRender()
    host.transitionEnd(child.id)
    expect(ended).toHaveBeenCalledTimes(1)
  })
})