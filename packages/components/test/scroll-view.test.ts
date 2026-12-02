import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createApp } from '@vuedraw/core'
import { TestHost } from '../../core/test/helpers'
import { ScrollView } from '../src/scroll-view'

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

function mockAnimationFrames() {
  let nextID = 1
  let timestamp = 0
  const callbacks = new Map<number, (timestamp: number) => void>()
  vi.stubGlobal('requestAnimationFrame', (callback: (timestamp: number) => void) => {
    const id = nextID++
    callbacks.set(id, callback)
    return id
  })
  vi.stubGlobal('cancelAnimationFrame', (id: number) => { callbacks.delete(id) })
  return {
    step(milliseconds: number) {
      timestamp += milliseconds
      const pending = [...callbacks.values()]
      callbacks.clear()
      pending.forEach((callback) => callback(timestamp))
    },
    get size() { return callbacks.size },
  }
}

function scrollComponent(wheel = vi.fn()) {
  return defineComponent({
    setup() {
      return () => h(ScrollView, {
        style: { width: 100, height: 50 },
        onWheel: wheel,
      }, () => Array.from({ length: 3 }, (_, index) => h('view', {
        key: index,
        style: { height: 30 },
      })))
    },
  })
}

afterEach(() => { vi.unstubAllGlobals() })

describe('ScrollView', () => {
  it('animates wheel scrolling smoothly and clamps both ends', async () => {
    const frames = mockAnimationFrames()
    const host = new TestHost()
    const wheel = vi.fn()
    const app = createApp(scrollComponent(wheel), host)
    app.mount()

    host.wheel(20, 10, 10)
    await flushRender()
    expect(host.frames.at(-1)?.boxes[0]).toMatchObject({ scrollTop: 0, maxScrollY: 40 })
    frames.step(16)
    await flushRender()
    const animated = host.frames.at(-1)?.boxes[0]?.scrollTop ?? 0
    expect(animated).toBeGreaterThan(0)
    expect(animated).toBeLessThan(20)

    for (let index = 0; index < 30; index += 1) frames.step(16)
    await flushRender()
    expect(host.frames.at(-1)?.boxes[0]?.scrollTop).toBe(20)

    host.wheel(120, 10, 10)
    for (let index = 0; index < 30; index += 1) frames.step(16)
    await flushRender()
    expect(host.frames.at(-1)?.boxes[0]?.scrollTop).toBe(40)

    host.wheel(-120, 10, 10)
    for (let index = 0; index < 30; index += 1) frames.step(16)
    await flushRender()
    expect(host.frames.at(-1)?.boxes[0]?.scrollTop).toBe(0)
    expect(wheel).toHaveBeenCalledTimes(3)
    app.unmount()
  })

  it('coalesces dragging to animation frames beyond its bounds until pointerup', async () => {
    const frames = mockAnimationFrames()
    const host = new TestHost()
    const app = createApp(scrollComponent(), host)
    app.mount()

    host.pointer('pointerdown', 96, 10)
    host.pointer('pointermove', 96, 20)
    expect(frames.size).toBe(1)
    frames.step(16)
    await flushRender()
    expect(host.frames.at(-1)?.boxes[0]?.scrollTop).toBeCloseTo(18)

    host.pointer('pointermove', 96, 100)
    frames.step(16)
    await flushRender()
    expect(host.frames.at(-1)?.boxes[0]?.scrollTop).toBe(40)

    host.pointer('pointerup', 96, 100)
    host.pointer('click', 96, 100)
    host.pointer('pointermove', 96, 0)
    await flushRender()
    expect(host.frames.at(-1)?.boxes[0]?.scrollTop).toBe(40)
    app.unmount()
  })

  it('cancels a pending animation when unmounted', () => {
    const frames = mockAnimationFrames()
    const host = new TestHost()
    const app = createApp(scrollComponent(), host)
    app.mount()
    host.wheel(20, 10, 10)
    expect(frames.size).toBe(1)
    app.unmount()
    expect(frames.size).toBe(0)
  })
})
