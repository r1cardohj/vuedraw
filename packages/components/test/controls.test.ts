import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, ref } from '@vuedraw/core'
import { findNativeText, findNativeType, TestHost } from '../../core/test/helpers'
import { CheckBox, drawCheckMark } from '../src/checkbox'
import { CanvasContext2D } from '../src/canvas'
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
  it('exposes checkbox semantics and toggles with Space', async () => {
    const host = new TestHost()
    const checked = ref(false)
    const change = vi.fn()
    const app = createApp(defineComponent({
      setup() {
        return () => h(CheckBox, {
          checked: checked.value,
          'onUpdate:checked': (value: boolean) => { checked.value = value },
          onChange: change,
          accessibility: { label: 'Accept terms' },
        })
      },
    }), host)
    app.mount()

    const checkbox = host.frames.at(-1)!.roots[0]!
    expect(checkbox.accessibility).toMatchObject({
      role: 'checkbox', label: 'Accept terms', checked: false, focusable: true,
    })
    host.keyDown('Tab')
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(checkbox.id)

    host.keyDown(' ')
    await flushRender()
    expect(checked.value).toBe(true)
    expect(change).toHaveBeenCalledWith(true)
    expect(host.frames.at(-1)?.roots[0]?.accessibility).toMatchObject({ checked: true })
    app.unmount()
  })

  it('draws a round-cap vector checkmark instead of a Unicode glyph', async () => {
    const host = new TestHost()
    vi.stubGlobal('__vuedrawNative', {
      setCanvas: (id: number, payload: string) => host.setCanvas(id, payload),
    })
    const app = createApp(defineComponent({
      setup() {
        return () => h('view', { selectable: true }, [
          h(CheckBox, { checked: true }),
          h('text', 'Task label'),
        ])
      },
    }), host)
    app.mount()
    await flushRender()
    const frame = host.frames.at(-1)
    expect(findNativeText(frame, '✓')).toBeUndefined()
    expect(findNativeText(frame, 'Task label')?.selectable).toBeNull()
    const canvas = findNativeType(frame, 'canvas')
    expect(canvas).toBeDefined()
    const payload = JSON.parse(host.canvases.get(canvas!.id)!) as { s: string[]; o: number[][] }
    expect(payload.o).toHaveLength(1)
    const op = payload.o[0]!
    expect(op[0]).toBe(5) // stroke
    expect(payload.s[op[5]!]).toBe('#ffffff')
    expect(op[13]).toBeGreaterThan(0) // lineWidth
    expect(op[15]).toBe(1) // round lineCap
    expect(op[16]).toBe(1) // round lineJoin
  })

  it('records a two-segment polyline for the check path', () => {
    const ctx = new CanvasContext2D()
    drawCheckMark(ctx, 16)
    const payload = JSON.parse(ctx.serialize()) as { o: number[][] }
    const op = payload.o[0]!
    let i = 13 + 4
    const count = op[i]!
    expect(count).toBe(3)
    i += 1
    const types: string[] = []
    for (let n = 0; n < count; n++) {
      const code = op[i]!
      const size = op[i + 1]!
      types.push(['M', 'L', 'C', 'Q', 'A', 'Z'][code]!)
      i += 2 + size
    }
    expect(types).toEqual(['M', 'L', 'L'])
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
