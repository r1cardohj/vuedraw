import { effectScope, ref } from '@vue/reactivity'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cubicBezier, easeOut, linear, setReducedMotion, spring, tween } from '../src/motion'

let queue: Map<number, (timestamp: number) => void>
let nextFrameID: number

function frame(timestamp: number): void {
  const callbacks = [...queue.values()]
  queue.clear()
  callbacks.forEach((callback) => callback(timestamp))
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

describe('cubicBezier', () => {
  it('pins the endpoints and matches linear control points', () => {
    const fn = cubicBezier(0.25, 0.25, 0.75, 0.75)
    expect(fn(0)).toBe(0)
    expect(fn(1)).toBe(1)
    expect(fn(0.3)).toBeCloseTo(0.3, 4)
    expect(fn(0.7)).toBeCloseTo(0.7, 4)
  })

  it('eases out ahead of linear at the midpoint', () => {
    expect(easeOut(0.5)).toBeGreaterThan(0.5)
  })
})

describe('tween', () => {
  it('interpolates across frames and resolves finished', async () => {
    const values: number[] = []
    const handle = tween({ from: 0, to: 100, duration: 100, ease: linear, onUpdate: (v) => values.push(v) })
    frame(0)
    frame(50)
    frame(100)
    expect(values).toEqual([0, 50, 100])
    await expect(handle.finished).resolves.toBeUndefined()
    expect(queue.size).toBe(0)
  })

  it('holds from during the delay', () => {
    const values: number[] = []
    tween({ from: 10, to: 20, duration: 100, delay: 100, ease: linear, onUpdate: (v) => values.push(v) })
    frame(0)
    frame(50)
    frame(100)
    frame(150)
    frame(200)
    expect(values).toEqual([10, 10, 10, 15, 20])
  })

  it('applies the target synchronously for non-positive durations', async () => {
    const values: number[] = []
    const handle = tween({ to: 42, duration: 0, onUpdate: (v) => values.push(v) })
    expect(values).toEqual([42])
    await expect(handle.finished).resolves.toBeUndefined()
    expect(queue.size).toBe(0)
  })

  it('stops on cancel and resolves finished', async () => {
    const values: number[] = []
    const handle = tween({ to: 100, duration: 100, ease: linear, onUpdate: (v) => values.push(v) })
    frame(0)
    frame(50)
    handle.cancel()
    frame(100)
    expect(values).toEqual([0, 50])
    expect(queue.size).toBe(0)
    await expect(handle.finished).resolves.toBeUndefined()
  })

  it('lands immediately under reduced motion', async () => {
    setReducedMotion(true)
    const values: number[] = []
    const handle = tween({ to: 50, duration: 100, onUpdate: (v) => values.push(v) })
    expect(values).toEqual([50])
    await expect(handle.finished).resolves.toBeUndefined()
    const target = ref(0)
    const value = spring(target)
    target.value = 10
    expect(value.value).toBe(10)
    expect(queue.size).toBe(0)
    setReducedMotion(false)
  })
})

describe('spring', () => {
  it('takes the first value immediately without frames', () => {
    const target = ref(7)
    const value = spring(target)
    expect(value.value).toBe(7)
    expect(queue.size).toBe(0)
  })

  it('settles at the target without overshoot at bounce 0', async () => {
    const target = ref(0)
    const value = spring(target, { duration: 300, bounce: 0 })
    target.value = 100
    expect(queue.size).toBe(1)
    let timestamp = 16
    const seen: number[] = []
    while (queue.size > 0 && timestamp < 5000) {
      frame(timestamp)
      seen.push(value.value)
      timestamp += 16
    }
    expect(value.value).toBe(100)
    expect(seen.every((v) => v <= 100 + 1e-9)).toBe(true)
    expect(seen[0]).toBe(0)
    expect(seen[1]).toBeGreaterThan(0)
  })

  it('overshoots with positive bounce', () => {
    const target = ref(0)
    const value = spring(target, { duration: 300, bounce: 0.5 })
    target.value = 100
    let timestamp = 0
    let peak = 0
    while (queue.size > 0 && timestamp < 5000) {
      frame(timestamp)
      peak = Math.max(peak, value.value)
      timestamp += 16
    }
    expect(value.value).toBe(100)
    expect(peak).toBeGreaterThan(100)
  })

  it('continues from the current value when retargeted mid-flight', () => {
    const target = ref(0)
    const value = spring(target, { duration: 400, bounce: 0 })
    target.value = 100
    frame(0)
    frame(64)
    const midway = value.value
    expect(midway).toBeGreaterThan(0)
    expect(midway).toBeLessThan(100)
    target.value = 0
    frame(80)
    expect(Math.abs(value.value - midway)).toBeLessThan(midway)
    let timestamp = 96
    while (queue.size > 0 && timestamp < 10000) {
      frame(timestamp)
      timestamp += 16
    }
    expect(value.value).toBe(0)
  })

  it('accepts physical parameters and a getter source', () => {
    const target = ref(0)
    const value = spring(() => target.value, { stiffness: 400, damping: 30 })
    target.value = 10
    let timestamp = 0
    while (queue.size > 0 && timestamp < 5000) {
      frame(timestamp)
      timestamp += 16
    }
    expect(value.value).toBe(10)
  })

  it('stops when its effect scope is disposed', () => {
    const scope = effectScope()
    const target = ref(0)
    scope.run(() => {
      const value = spring(target)
      target.value = 100
      expect(value.value).toBe(0)
    })
    expect(queue.size).toBe(1)
    scope.stop()
    frame(0)
    expect(queue.size).toBe(0)
  })
})