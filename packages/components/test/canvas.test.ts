import { defineComponent, h, nextTick, ref } from '@vue/runtime-core'
import { afterEach, describe, expect, it, vi } from 'vitest'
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
  s: string[]
  o: number[][]
}

/** Pulls the paths a flat fill or stroke op carries. */
function pathOf(op: number[]): { t: string; p: number[] }[] {
  let i = 13
  if (op[0] === 4) i += 1
  else if (op[0] === 5) i += 4
  const count = op[i] ?? 0
  i += 1
  const names = ['M', 'L', 'C', 'Q', 'A', 'Z']
  const out: { t: string; p: number[] }[] = []
  for (let n = 0; n < count; n++) {
    const code = op[i]!
    const size = op[i + 1] ?? 0
    i += 2
    out.push({ t: names[code]!, p: op.slice(i, i + size) })
    i += size
  }
  return out
}

function colorOf(payload: Payload, op: number[]): string {
  const index = op[5]!
  return index < 0 ? '' : payload.s[index]!
}

/** Points the native bridge at a host that records published canvases. */
function bridgeTo(host: TestHost): void {
  vi.stubGlobal('__vuedrawNative', {
    setCanvas: (id: number, payload: string) => host.setCanvas(id, payload),
  })
}

afterEach(() => { vi.unstubAllGlobals() })

/** The recording the Canvas published for the first canvas node. */
function payloadOf(host: TestHost, frame: NativeFrameInput | undefined): Payload {
  const node = findNativeType(frame, 'canvas')
  expect(node).toBeDefined()
  const payload = host.canvases.get(node!.id)
  expect(payload).toBeDefined()
  return JSON.parse(payload!) as Payload
}

describe('CanvasContext2D', () => {
  it('records rect fills with style and transform', () => {
    const ctx = new CanvasContext2D()
    ctx.fillStyle = '#ff0000'
    ctx.globalAlpha = 0.5
    ctx.translate(10, 20)
    ctx.fillRect(1, 2, 3, 4)
    const payload = JSON.parse(ctx.serialize()) as { s: string[]; o: number[][] }
    expect(payload.o).toHaveLength(1)
    const op = payload.o[0]!
    expect(op.slice(0, 5)).toEqual([1, 1, 2, 3, 4])
    expect(payload.s[op[5]!]).toBe('#ff0000')
    expect(op[6]).toBe(0.5)
    expect(op.slice(7, 13)).toEqual([1, 0, 0, 1, 10, 20])
  })

  it('composes transforms in call order', () => {
    const ctx = new CanvasContext2D()
    ctx.translate(10, 0)
    ctx.scale(2, 2)
    ctx.fillRect(1, 1, 1, 1)
    const payload = JSON.parse(ctx.serialize()) as { o: number[][] }
    // scale applies first, then translate: x' = 2x + 10
    expect(payload.o[0]!.slice(7, 13)).toEqual([2, 0, 0, 2, 10, 0])
  })

  it('save and restore isolate state', () => {
    const ctx = new CanvasContext2D()
    ctx.fillStyle = '#111111'
    ctx.save()
    ctx.fillStyle = '#222222'
    ctx.translate(5, 5)
    ctx.restore()
    ctx.fillRect(0, 0, 1, 1)
    const payload = JSON.parse(ctx.serialize()) as { s: string[]; o: number[][] }
    expect(colorOf(payload as Payload, payload.o[0]!)).toBe('#111111')
    expect(payload.o[0]!.slice(7, 13)).toEqual([1, 0, 0, 1, 0, 0])
  })

  it('connects an arc to the current point', () => {
    const ctx = new CanvasContext2D()
    ctx.moveTo(0, 0)
    ctx.arc(10, 0, 5, Math.PI, 0)
    expect((JSON.parse(ctx.serialize()) as { o: number[][] }).o).toHaveLength(0)
    ctx.fill()
    const payload = JSON.parse(ctx.serialize()) as { o: number[][] }
    const path = pathOf(payload.o[0]!)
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
    expect(ctx.serialize()).toBe('{"s":[],"o":[]}')
    expect(ctx.empty).toBe(true)
    expect(ctx.fillStyle).toBe('#000000')
  })
})

describe('Canvas', () => {
  it('serializes the draw callback into the canvas node', async () => {
    const host = new TestHost()
    bridgeTo(host)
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
    const payload = payloadOf(host, host.frames.at(-1))
    expect(payload.w).toBe(100)
    expect(payload.h).toBe(50)
    expect(payload.v).toBe(1)
    expect(payload.o).toHaveLength(1)
    const node = findNativeType(host.frames.at(-1), 'canvas')!
    expect(node.style.width).toBe(100)
    expect(node.style.height).toBe(50)
  })

  it('bumps the version only when the drawing changes', async () => {
    const host = new TestHost()
    bridgeTo(host)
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
    expect(payloadOf(host, host.frames.at(-1)).v).toBe(1)

    color.value = '#0000ff'
    await flushRender()
    const changed = payloadOf(host, host.frames.at(-1))
    expect(changed.v).toBe(2)
    expect(colorOf(changed, changed.o[0]!)).toBe('#0000ff')

    tick.value += 1
    await flushRender()
    expect(payloadOf(host, host.frames.at(-1)).v).toBe(2)
  })

  it('exposes an imperative context and redraw', async () => {
    const host = new TestHost()
    bridgeTo(host)
    const canvasRef = ref<{ context: CanvasContext2D; redraw: () => void } | null>(null)
    const app = createApp(defineComponent({
      setup() {
        return () => h(Canvas, { ref: canvasRef, width: 10, height: 10 })
      },
    }), host)
    app.mount()
    await flushRender()
    expect(host.canvases.size).toBe(0)

    const exposed = canvasRef.value!
    exposed.context.fillStyle = '#123456'
    exposed.context.fillRect(0, 0, 5, 5)
    exposed.redraw()
    await flushRender()
    const payload = payloadOf(host, host.frames.at(-1))
    expect(payload.v).toBe(1)
    expect(colorOf(payload, payload.o[0]!)).toBe('#123456')

    exposed.redraw()
    await flushRender()
    expect(payloadOf(host, host.frames.at(-1)).v).toBe(1)
  })

  it('re-rasterizes when the size changes', async () => {
    const host = new TestHost()
    bridgeTo(host)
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
    const payload = payloadOf(host, host.frames.at(-1))
    expect(payload.w).toBe(20)
    expect(payload.v).toBe(2)
    expect(collect(host.frames.at(-1), (node) => node.type === 'canvas')).toHaveLength(1)
  })
})
describe('Canvas drawing APIs', () => {
  it('records a linear gradient style', () => {
    const ctx = new CanvasContext2D()
    const gradient = ctx.createLinearGradient(0, 0, 10, 0)
    ctx.addColorStop(gradient, 0, '#ff0000')
    ctx.addColorStop(gradient, 1, '#0000ff')
    ctx.fillStyle = gradient
    ctx.fillRect(0, 0, 10, 10)
    const payload = JSON.parse(ctx.serialize()) as { s: string[]; o: number[][] }
    const op = payload.o[0]!
    expect(op[5]).toBe(-2)
    // gradient header follows the 13 header fields: kind, x0, y0, x1, y1
    expect(op.slice(13, 18)).toEqual([0, 0, 0, 10, 0])
    expect(op[18]).toBe(2)
    expect(payload.s[op[20]!]).toBe('#ff0000')
    expect(payload.s[op[22]!]).toBe('#0000ff')
  })

  it('records a radial gradient', () => {
    const ctx = new CanvasContext2D()
    const gradient = ctx.createRadialGradient(5, 5, 0, 5, 5, 10)
    ctx.addColorStop(gradient, 0.5, '#fff')
    ctx.fillStyle = gradient
    ctx.beginPath()
    ctx.arc(5, 5, 10, 0, Math.PI * 2)
    ctx.fill()
    const payload = JSON.parse(ctx.serialize()) as { o: number[][] }
    const op = payload.o[0]!
    // A fill carries rule then its path, and the gradient after that.
    let i = 14
    const segments = op[14]!
    i += 1
    for (let n = 0; n < segments; n++) {
      const size = op[i + 1]!
      i += 2 + size
    }
    expect(op[i]).toBe(1) // radial
    expect(op.slice(i + 1, i + 7)).toEqual([5, 5, 0, 5, 5, 10])
  })

  it('clips the drawing that follows and keeps it across save and restore', () => {
    const ctx = new CanvasContext2D()
    ctx.beginPath()
    ctx.rect(0, 0, 10, 10)
    ctx.clip()
    ctx.save()
    ctx.beginPath()
    ctx.rect(0, 0, 4, 4)
    ctx.clip()
    ctx.fillRect(0, 0, 20, 20)
    ctx.restore()
    ctx.fillRect(0, 0, 20, 20)
    const payload = JSON.parse(ctx.serialize()) as { o: number[][] }
    const ops = payload.o
    expect(ops[0]![0]).toBe(8)
    // Each fill carries decor: clip flag, dash count, then the clip path.
    const clipped = ops.find((op) => op[0] === 1 && op[13] === 1)
    expect(clipped).toBeDefined()
  })

  it('dashes strokes with setLineDash', () => {
    const ctx = new CanvasContext2D()
    ctx.setLineDash([4, 2])
    ctx.beginPath()
    ctx.moveTo(0, 0)
    ctx.lineTo(10, 0)
    ctx.stroke()
    const payload = JSON.parse(ctx.serialize()) as { o: number[][] }
    const op = payload.o[0]!
    // The decor tail is the clip flag, then the dash pattern.
    const tail = op.slice(-4)
    expect(tail).toEqual([0, 2, 4, 2])
  })

  it('draws part of an image with the nine argument form', () => {
    const ctx = new CanvasContext2D()
    ctx.drawImage('img.png', 2, 3, 4, 5, 10, 20, 40, 50)
    const payload = JSON.parse(ctx.serialize()) as { o: number[][] }
    const op = payload.o[0]!
    expect(op.slice(1, 5)).toEqual([10, 20, 40, 50])
    expect(op.slice(14, 18)).toEqual([2, 3, 4, 5])
  })
})
