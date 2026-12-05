import { defineComponent, h, nextTick, Fragment } from '@vue/runtime-core'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, ref } from '@vuedraw/core'
import { TestHost } from '../../core/test/helpers'
import { TransitionGroup } from '../src/transition-group'
import { View, Text } from '../src/index'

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

function mountGroup(initial: string[]) {
  const host = new TestHost()
  const items = ref(initial)
  const app = createApp(defineComponent({
    setup() {
      return () => h(TransitionGroup, { stagger: 30, duration: 200 }, () =>
        items.value.map((key) => h('view', { key, style: { height: 20 } })),
      )
    },
  }), host)
  app.mount()
  return { host, items }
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

describe('TransitionGroup', () => {
  it('shows the initial list immediately and staggers later additions', async () => {
    const { host, items } = mountGroup(['a', 'b'])
    const roots = host.frames.at(-1)!.roots
    expect(roots).toHaveLength(2)
    expect(roots[0]!.style.opacity).toBe(1)
    expect(roots[1]!.style.opacity).toBe(1)
    items.value = ['a', 'b', 'c']
    await flushRender()
    const added = host.frames.at(-1)!.roots
    expect(added).toHaveLength(3)
    expect(added[2]!.style.transition).toBe('all 200ms ease-out 60ms')
    expect(added[2]!.style.opacity).toBe(1)
  })

  it('keeps a removed item mounted until its transitionend', async () => {
    const { host, items } = mountGroup(['a', 'b'])
    frame(0)
    await flushRender()
    const removedId = host.frames.at(-1)!.roots[1]!.id
    items.value = ['a']
    await flushRender()
    const leaving = host.frames.at(-1)!.roots
    expect(leaving).toHaveLength(2)
    expect(leaving[1]!.id).toBe(removedId)
    expect(leaving[1]!.style.opacity).toBe(0)
    host.transitionEnd(removedId)
    await flushRender()
    expect(host.frames.at(-1)!.roots).toHaveLength(1)
  })

  it('flattens fragment children from v-for', async () => {
    const host = new TestHost()
    const items = ref(['a', 'b'])
    const app = createApp(defineComponent({
      setup() {
        return () => h(TransitionGroup, {}, () => h(Fragment, items.value.map((key) => h(View, { key, class: 'group-row' }, () => h(Text, key)))))
      },
    }), host)
    app.mount()
    expect(host.frames.at(-1)!.roots).toHaveLength(2)
    frame(0)
    await flushRender()
    expect(host.frames.at(-1)!.roots[0]!.style.opacity).toBe(1)
  })

  it('cancels a leave when the key returns', async () => {
    const { host, items } = mountGroup(['a', 'b'])
    frame(0)
    await flushRender()
    const removedId = host.frames.at(-1)!.roots[1]!.id
    items.value = ['a']
    await flushRender()
    items.value = ['a', 'b']
    await flushRender()
    const resumed = host.frames.at(-1)!.roots
    expect(resumed).toHaveLength(2)
    expect(resumed[1]!.id).toBe(removedId)
    expect(resumed[1]!.style.opacity).toBe(1)
    host.transitionEnd(removedId)
    await flushRender()
    expect(host.frames.at(-1)!.roots).toHaveLength(2)
  })
})