import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createApp } from '@vuedraw/core'
import type { NativeFrameInput } from '@vuedraw/renderer-interface'
import { findNativeType, TestHost } from '../../core/test/helpers'
import { Icon } from '../src/icon'

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

function bridgeTo(host: TestHost): void {
  vi.stubGlobal('__vuedrawNative', {
    setCanvas: (id: number, payload: string) => host.setCanvas(id, payload),
  })
}

interface Payload {
  w: number
  h: number
  s: string[]
  o: number[][]
}

function payloadOf(host: TestHost, frame: NativeFrameInput | undefined): { node: NonNullable<ReturnType<typeof findNativeType>>; payload: Payload } {
  const node = findNativeType(frame, 'canvas')
  expect(node).toBeDefined()
  const recorded = host.canvases.get(node!.id)
  expect(recorded).toBeDefined()
  return { node: node!, payload: JSON.parse(recorded!) as Payload }
}

function segmentsOf(op: number[]): { t: number; p: number[] }[] {
  // head (13) + lineWidth, miterLimit, cap, join, then the segment table.
  let i = 17
  const count = op[i] ?? 0
  i += 1
  const out: { t: number; p: number[] }[] = []
  for (let n = 0; n < count; n++) {
    const code = op[i]!
    const size = op[i + 1] ?? 0
    i += 2
    out.push({ t: code, p: op.slice(i, i + size) })
    i += size
  }
  return out
}

afterEach(() => { vi.unstubAllGlobals() })

describe('Icon', () => {
  it('strokes its path at the requested size, color and scale', async () => {
    const host = new TestHost()
    bridgeTo(host)
    const app = createApp(defineComponent({
      setup() {
        return () => h(Icon, { name: 'bold', size: 48, color: '#ff0000', strokeWidth: 2 })
      },
    }), host)
    app.mount()
    await flushRender()

    const { node, payload } = payloadOf(host, host.frames.at(-1))
    expect(node.style.width).toBe(48)
    expect(node.style.height).toBe(48)

    const stroke = payload.o.find((op) => op[0] === 5)
    expect(stroke).toBeDefined()
    expect(stroke![13]).toBe(2)
    expect(stroke![7]).toBe(2)
    expect(payload.s[stroke![5]!]).toBe('#ff0000')
    const segments = segmentsOf(stroke!)
    expect(segments.length).toBeGreaterThan(0)
    expect(segments.some((segment) => segment.t === 2 || segment.t === 3)).toBe(true)
    app.unmount()
  })

  it('draws circle parts as arcs', async () => {
    const host = new TestHost()
    bridgeTo(host)
    const app = createApp(defineComponent({
      setup() {
        return () => h(Icon, { name: 'more', size: 24 })
      },
    }), host)
    app.mount()
    await flushRender()

    const { payload } = payloadOf(host, host.frames.at(-1))
    const strokes = payload.o.filter((op) => op[0] === 5)
    expect(strokes).toHaveLength(3)
    for (const stroke of strokes) {
      const segments = segmentsOf(stroke)
      expect(segments.map((segment) => segment.t)).toEqual([0, 4])
      expect(segments[1]!.p[2]).toBe(1.25)
    }
    app.unmount()
  })
})
