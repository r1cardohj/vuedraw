import { defineComponent, h, nextTick, ref } from '@vue/runtime-core'
import { describe, expect, it } from 'vitest'
import { createApp } from '@vuedraw/core'
import { findNativeType, TestHost } from '../../core/test/helpers'
import type { NativeFrameInput, NativeNode } from '@vuedraw/renderer-interface'
import { Canvas, CanvasContext2D } from '../src/canvas'

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

function collect(frame: NativeFrameInput | undefined, predicate: (node: NativeNode) => boolean): NativeNode[] {
  const result: NativeNode[] = []
  const visit = (node: NativeNode): void => {
    if (predicate(node)) result.push(node)
    node.children.forEach(visit)
  }
  frame?.roots.forEach(visit)
  return result
}

interface Payload {
  w: number
  h: number
  v: number
  ops: Record<string, unknown>[]
}

function payloadOf(frame: NativeFrameInput | undefined): Payload {
  const node = findNativeType(frame, 'canvas')
  expect(node).toBeDefined()
  return JSON.parse(node!.canvas) as Payload
}

describe('CanvasContext2D', () => {
  it('records rect fills with style and transform', () => {
    const ctx = new CanvasContext2D()
    ctx.fillStyle = '#ff0000'
    ctx.globalAlpha = 0.5
    ctx.translate(10, 20)
    ctx.fillRect(1, 2, 3, 4)
    const ops = JSON.parse(ctx.serialize()) as Record<string, unknown>[]
    expect(ops).toHaveLength(1)
    expect(ops[0]).toMatchObject({ op: 'fillRect', x: 1, y: 2, w: 3, h: 4, color: '#ff0000', alpha: 0.5 })
    expect(ops[0]!.tf).toEqual([1, 0, 0, 1, 10, 20])
  })

  it('composes transforms in call order', () => {
    const ctx = new CanvasContext2D()
    ctx.translate(10, 0)
    ctx.scale(2, 2)
    ctx.fillRect(1, 1, 1, 1)
    const ops = JSON.parse(ctx.serialize()) as Record<string, unknown>[]
    // scale applies first, then translate: x' = 2x + 10
    expect(ops[0]!.tf).toEqual([2, 0, 0, 2, 10, 0])
  })

  it('save and restore isolate state', () => {
    const ctx = new CanvasContext2D()
    ctx.fillStyle = '#111111'
    ctx.save()
    ctx.fillStyle = '#222222'
    ctx.translate(5, 5)
    ctx.restore()
    ctx.fillRect(0, 0, 1, 1)
    const ops = JSON.parse(ctx.serialize()) as Record<string, unknown>[]
    expect(ops[0]!.color).toBe('#111111')
    expect(ops[0]!.tf).toEqual([1, 0, 0, 1, 0, 0])
  })

  it('connects an arc to the current point', () => {
    const ctx = new CanvasContext2D()
    ctx.moveTo(0, 0)
    ctx.arc(10, 0, 5, Math.PI, 0)
    const ops = JSON.parse(ctx.serialize()) as Record<string, unknown>[]
    expect(ops).toHaveLength(0)
    ctx.fill()
    const filled = JSON.parse(ctx.serialize()) as Record<string, unknown>[]
    const path = filled[0]!.path as { t: string; p: number[] }[]
    expect(path[0]).toEqual({ t: 'M', p: [0, 0] })
    expect(path[1]!.t).toBe('L')
    expect(path[1]!.p[0]).toBeCloseTo(5)
    expect(path[1]!.p[1]).toBeCloseTo(0)
    expect(path[2]!.t).toBe('A')
  })

  it('reset drops commands and state', () => {
    const ctx = new CanvasContext2D()
    ctx.fillStyle = '#ff0000'
    ctx.fillRect(0, 0, 1, 1)
    ctx.reset()
    expect(ctx.serialize()).toBe('[]')
    expect(ctx.fillStyle).toBe('#000000')
  })
})

describe('Canvas', () => {
  it('serializes the draw callback into the canvas node', async () => {
    const host = new TestHost()
    const app = createApp(defineComponent({
      setup() {
        return () => h(Canvas, {
          width: 100,
          height: 50,
          draw: (ctx: CanvasContext2D) => {
            ctx.fillStyle = '#00ff00'
            ctx.fillRect(0, 0, 100, 50)
          },
        })
      },
    }), host)
    app.mount()
    await flushRender()
    const payload = payloadOf(host.frames.at(-1))
    expect(payload.w).toBe(100)
    expect(payload.h).toBe(50)
    expect(payload.v).toBe(1)
    expect(payload.ops).toHaveLength(1)
    const node = findNativeType(host.frames.at(-1), 'canvas')!
    expect(node.style.width).toBe(100)
    expect(node.style.height).toBe(50)
  })

  it('bumps the version only when the drawing changes', async () => {
    const host = new TestHost()
    const color = ref('#ff0000')
    const tick = ref(0)
    const app = createApp(defineComponent({
      setup() {
        return () => {
          void tick.value
          return h(Canvas, {
            width: 10,
            height: 10,
            draw: (ctx: CanvasContext2D) => {
              ctx.fillStyle = color.value
              ctx.fillRect(0, 0, 10, 10)
            },
          })
        }
      },
    }), host)
    app.mount()
    await flushRender()
    expect(payloadOf(host.frames.at(-1)).v).toBe(1)

    color.value = '#0000ff'
    await flushRender()
    const changed = payloadOf(host.frames.at(-1))
    expect(changed.v).toBe(2)
    expect(changed.ops[0]!.color).toBe('#0000ff')

    tick.value += 1
    await flushRender()
    expect(payloadOf(host.frames.at(-1)).v).toBe(2)
  })

  it('exposes an imperative context and redraw', async () => {
    const host = new TestHost()
    const canvasRef = ref<{ context: CanvasContext2D; redraw: () => void } | null>(null)
    const app = createApp(defineComponent({
      setup() {
        return () => h(Canvas, { ref: canvasRef, width: 10, height: 10 })
      },
    }), host)
    app.mount()
    await flushRender()
    expect(findNativeType(host.frames.at(-1), 'canvas')!.canvas).toBe('')

    const exposed = canvasRef.value!
    exposed.context.fillStyle = '#123456'
    exposed.context.fillRect(0, 0, 5, 5)
    exposed.redraw()
    await flushRender()
    const payload = payloadOf(host.frames.at(-1))
    expect(payload.v).toBe(1)
    expect(payload.ops[0]!.color).toBe('#123456')

    exposed.redraw()
    await flushRender()
    expect(payloadOf(host.frames.at(-1)).v).toBe(1)
  })

  it('re-rasterizes when the size changes', async () => {
    const host = new TestHost()
    const width = ref(10)
    const app = createApp(defineComponent({
      setup() {
        return () => h(Canvas, {
          width: width.value,
          height: 10,
          draw: (ctx: CanvasContext2D) => { ctx.fillRect(0, 0, 1, 1) },
        })
      },
    }), host)
    app.mount()
    await flushRender()
    width.value = 20
    await flushRender()
    const payload = payloadOf(host.frames.at(-1))
    expect(payload.w).toBe(20)
    expect(payload.v).toBe(2)
    expect(collect(host.frames.at(-1), (node) => node.type === 'canvas')).toHaveLength(1)
  })
})