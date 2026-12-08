import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, ref } from '@vuedraw/core'
import { findNativeText, TestHost } from '../../core/test/helpers'
import { CheckBox } from '../src/checkbox'
import { Switch } from '../src/switch'
import { Progress } from '../src/progress'
import { Slider } from '../src/slider'

let queue: Map<number, (timestamp: number) => void>
let nextFrameID: number

function frame(timestamp = 0): void {
  const callbacks = [...queue.values()]
  queue.clear()
  callbacks.forEach((callback) => callback(timestamp))
}

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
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

describe('CheckBox', () => {
  it('keeps its decorative checkmark out of parent selection scopes', () => {
    const host = new TestHost()
    const app = createApp(defineComponent({
      setup() {
        return () => h('view', { selectable: true }, [
          h(CheckBox, { checked: true }),
          h('text', 'Task label'),
        ])
      },
    }), host)
    app.mount()
    const frame = host.frames.at(-1)
    expect(findNativeText(frame, '✓')?.selectable).toBe(false)
    expect(findNativeText(frame, 'Task label')?.selectable).toBeNull()
  })
})

describe('Switch', () => {
  it('toggles and slides the knob with a glass track', async () => {
    const host = new TestHost()
    const on = ref(false)
    const app = createApp(defineComponent({
      setup() {
        return () => h(Switch, { modelValue: on.value, 'onUpdate:modelValue': (v: boolean) => { on.value = v } })
      },
    }), host)
    app.mount()
    const track = host.frames.at(-1)!.roots[0]!
    expect(track.style.backgroundColor).toBe('#78788047')
    expect(track.children[0]!.style.transform).toBe('translate(0px, 0px)')
    host.clickElement(track.id)
    await flushRender()
    expect(on.value).toBe(true)
    const updated = host.frames.at(-1)!.roots[0]!
    expect(updated.style.backgroundColor).toBe('#0A84FF')
    expect(updated.children[0]!.style.transform).toBe('translate(20px, 0px)')
  })
})

describe('Progress', () => {
  it('fills a capsule fraction of the track', () => {
    const host = new TestHost()
    const app = createApp(defineComponent({
      setup() {
        return () => h(Progress, { value: 0.5 })
      },
    }), host)
    app.mount()
    const track = host.frames.at(-1)!.roots[0]!
    expect(track.style.overflowY).toBe('hidden')
    expect(track.children[0]!.style.width).toBe('50%')
    expect(track.children[0]!.style.backgroundColor).toBe('#0A84FF')
  })

  it('delegates indeterminate animation to the native renderer', () => {
    const host = new TestHost()
    const app = createApp(defineComponent({
      setup() {
        return () => h(Progress, { indeterminate: true })
      },
    }), host)
    app.mount()
    const fill = host.frames.at(-1)!.roots[0]!.children[0]!
    expect(fill.style.width).toBe('30%')
    expect(fill.style.indeterminate).toBe(true)
    expect(fill.style.transform).toBeUndefined()
    expect(queue.size).toBe(0)
  })
})

describe('Slider', () => {
  function mountSlider(initial: number) {
    const host = new TestHost()
    const value = ref(initial)
    const app = createApp(defineComponent({
      setup() {
        return () => h(Slider, { modelValue: value.value, min: 0, max: 100, 'onUpdate:modelValue': (v: number) => { value.value = v } })
      },
    }), host)
    app.mount()
    const outer = host.frames.at(-1)!.roots[0]!
    host.layout(outer.id, { x: 0, y: 0, width: 200, height: 28, scrollTop: 0, maxScrollY: 0 })
    return { host, value, outer }
  }

  it('emits value from native drag moves', async () => {
    const { host, value, outer } = mountSlider(0)
    await flushRender()
    const knob = host.frames.at(-1)!.roots[0]!.children[1]!
    host.dragEvent(knob.id, { type: 'start', x: 0, y: 0, vx: 0, vy: 0 })
    host.dragEvent(knob.id, { type: 'move', x: 88, y: 0, vx: 0, vy: 0 })
    expect(value.value).toBe(0)
    frame()
    await flushRender()
    expect(value.value).toBeCloseTo(50, 0)
    host.dragEvent(knob.id, { type: 'settle', x: 88, y: 0, vx: 0, vy: 0 })
    await flushRender()
    expect(value.value).toBeCloseTo(50, 0)
    expect(outer).toBeDefined()
  })

  it('sets value by clicking the track, following the knob spring', async () => {
    const { host, value } = mountSlider(0)
    await flushRender()
    const root = host.frames.at(-1)!.roots[0]!
    const track = root.children[0]!
    const knob = root.children[1]!
    host.pointer('click', 100, 10, track.id)
    await flushRender()
    host.dragEvent(knob.id, { type: 'move', x: 88, y: 0, vx: 0, vy: 0 })
    frame()
    await flushRender()
    expect(value.value).toBeCloseTo(50, 0)
    host.dragEvent(knob.id, { type: 'settle', x: 88, y: 0, vx: 0, vy: 0 })
    await flushRender()
    expect(value.value).toBeCloseTo(50, 0)
  })
})