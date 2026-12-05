import { getCurrentScope, onScopeDispose, readonly, ref, watch, computed, type Ref, type ComputedRef } from '@vue/reactivity'
import type { Style } from '@vuedraw/renderer-interface'

export type Easing = (t: number) => number

let reducedMotion = false

/** Makes tween/spring land on their targets immediately, as the native engine does. */
export function setReducedMotion(value: boolean): void {
  reducedMotion = value
}

export function prefersReducedMotion(): boolean {
  return reducedMotion
}

export const linear: Easing = (t) => t

/**
 * Returns the CSS cubic-bezier(x1, y1, x2, y2) easing function.
 * Control points x1/x2 outside [0, 1] are clamped, as in CSS.
 */
export function cubicBezier(x1: number, y1: number, x2: number, y2: number): Easing {
  const cx = 3 * clamp01(x1)
  const bx = 3 * (clamp01(x2) - clamp01(x1)) - cx
  const ax = 1 - cx - bx
  const cy = 3 * y1
  const by = 3 * (y2 - y1) - cy
  const ay = 1 - cy - by
  const sampleX = (t: number) => ((ax * t + bx) * t + cx) * t
  const sampleY = (t: number) => ((ay * t + by) * t + cy) * t
  const sampleDX = (t: number) => (3 * ax * t + 2 * bx) * t + cx
  return (x) => {
    if (x <= 0) return 0
    if (x >= 1) return 1
    let t = x
    for (let i = 0; i < 8; i++) {
      const error = sampleX(t) - x
      if (Math.abs(error) < 1e-6) return sampleY(t)
      const derivative = sampleDX(t)
      if (Math.abs(derivative) < 1e-6) break
      t -= error / derivative
    }
    let low = 0
    let high = 1
    t = x
    while (high - low > 1e-6) {
      if (sampleX(t) < x) low = t
      else high = t
      t = (low + high) / 2
    }
    return sampleY(t)
  }
}

function clamp01(value: number): number {
  return Math.min(1, Math.max(0, value))
}

export const easeIn: Easing = cubicBezier(0.42, 0, 1, 1)
export const easeOut: Easing = cubicBezier(0, 0, 0.58, 1)
export const easeInOut: Easing = cubicBezier(0.42, 0, 0.58, 1)
export const ease: Easing = cubicBezier(0.25, 0.1, 0.25, 1)

export const easings = { linear, ease, easeIn, easeOut, easeInOut } as const

export interface TweenOptions {
  /** Start value; defaults to 0. */
  from?: number
  to: number
  /** Milliseconds; <= 0 applies `to` synchronously. */
  duration: number
  /** Milliseconds to hold `from` before moving; defaults to 0. */
  delay?: number
  /** Defaults to easeOut. */
  ease?: Easing
  onUpdate: (value: number) => void
}

export interface AnimationHandle {
  cancel(): void
  /** Resolves when the tween reaches `to`, or when cancel() is called. */
  finished: Promise<void>
}

/**
 * Drives onUpdate from `from` to `to` over `duration` using
 * requestAnimationFrame. Requires a running window (the desktop renderer
 * installs requestAnimationFrame); throws otherwise.
 */
export function tween(options: TweenOptions): AnimationHandle {
  const from = options.from ?? 0
  const { to, onUpdate } = options
  const duration = reducedMotion ? 0 : options.duration
  const delay = options.delay ?? 0
  const easeFn = options.ease ?? easeOut
  let resolveFinished: () => void = () => {}
  const finished = new Promise<void>((resolve) => { resolveFinished = resolve })
  if (duration <= 0) {
    onUpdate(to)
    resolveFinished()
    return { cancel() {}, finished }
  }
  const request = globalThis.requestAnimationFrame
  const cancel = globalThis.cancelAnimationFrame
  if (typeof request !== 'function') {
    throw new Error('tween requires requestAnimationFrame (a running vuedraw window)')
  }
  let frameID = 0
  let started: number | null = null
  let done = false
  const stop = () => {
    if (done) return
    done = true
    if (frameID) cancel?.(frameID)
    frameID = 0
    resolveFinished()
  }
  const step = (timestamp: number) => {
    frameID = 0
    if (done) return
    if (started === null) started = timestamp
    const elapsed = timestamp - started - delay
    if (elapsed < 0) {
      onUpdate(from)
      frameID = request(step)
      return
    }
    const progress = Math.min(1, elapsed / duration)
    onUpdate(from + (to - from) * easeFn(progress))
    if (progress >= 1) stop()
    else frameID = request(step)
  }
  frameID = request(step)
  return { cancel: stop, finished }
}

export interface AnimatedStyleOptions {
  /** Milliseconds; defaults to 200. */
  duration?: number
  /** CSS easing name or cubic-bezier(...); defaults to 'ease-out'. */
  ease?: string
  /** Milliseconds; defaults to 0. */
  delay?: number
  /** Properties to animate; defaults to 'all'. */
  properties?: string[]
}

/**
 * Returns a computed style that applies `target()` with a native
 * transition declaration, so changes animate on native frames without
 * re-running Vue per frame.
 */
export function useAnimatedStyle(target: () => Style, options: AnimatedStyleOptions = {}): ComputedRef<Style> {
  const duration = options.duration ?? 200
  const ease = options.ease ?? 'ease-out'
  const delay = options.delay ?? 0
  const spec = `${duration}ms ${ease}${delay > 0 ? ` ${delay}ms` : ''}`
  const properties = options.properties?.length ? options.properties : ['all']
  const transition = properties.map((property) => `${property} ${spec}`).join(', ')
  return computed(() => ({ ...target(), transition }))
}

export interface SpringOptions {
  /**
   * Perceived settle time in milliseconds; defaults to 500.
   * Ignored when stiffness/damping are given.
   */
  duration?: number
  /**
   * 0 arrives without overshoot, toward 1 bounces more; negative values
   * arrive more slowly without overshoot. Defaults to 0.
   * Ignored when stiffness/damping are given.
   */
  bounce?: number
  stiffness?: number
  damping?: number
  mass?: number
  /** Distance from target considered at rest; defaults to 0.001. */
  restDelta?: number
  /** Speed considered at rest; defaults to 0.001. */
  restSpeed?: number
}

/**
 * Returns a read-only ref that follows `source` (a ref or getter) with a
 * spring. The first value is taken immediately; later target changes keep
 * the current velocity. Stops when the surrounding effect scope is disposed.
 * Requires a running window once the target changes.
 */
export function spring(source: Ref<number> | (() => number), options: SpringOptions = {}): Readonly<Ref<number>> {
  const read = typeof source === 'function' ? source : () => source.value
  const mass = options.mass ?? 1
  let omega: number
  let zeta: number
  if (options.stiffness != null || options.damping != null) {
    const stiffness = options.stiffness ?? 100
    const damping = options.damping ?? 10
    omega = Math.sqrt(stiffness / mass)
    zeta = damping / (2 * Math.sqrt(stiffness * mass))
  } else {
    const duration = Math.max(1, options.duration ?? 500) / 1000
    omega = (2 * Math.PI) / duration
    zeta = 1 - (options.bounce ?? 0)
  }
  const restDelta = options.restDelta ?? 0.001
  const restSpeed = options.restSpeed ?? 0.001
  const output = ref(read())
  let target = output.value
  let offset = 0
  let velocity = 0
  let startTime = 0
  let lastTimestamp = 0
  let frameID = 0
  let running = false

  // Exact damped-spring position/velocity at t seconds from (offset, velocity).
  const evaluate = (t: number): [number, number] => {
    if (zeta < 1) {
      const alpha = zeta * omega
      const wd = omega * Math.sqrt(1 - zeta * zeta)
      const decay = Math.exp(-alpha * t)
      const b = (velocity + alpha * offset) / wd
      const cos = Math.cos(wd * t)
      const sin = Math.sin(wd * t)
      return [
        decay * (offset * cos + b * sin),
        decay * (velocity * cos - ((alpha * velocity + omega * omega * offset) / wd) * sin),
      ]
    }
    if (zeta === 1) {
      const decay = Math.exp(-omega * t)
      const b = velocity + omega * offset
      return [(offset + b * t) * decay, (velocity - b * omega * t) * decay]
    }
    const s = omega * Math.sqrt(zeta * zeta - 1)
    const r1 = -zeta * omega + s
    const r2 = -zeta * omega - s
    const c2 = (velocity - r1 * offset) / (r2 - r1)
    const c1 = offset - c2
    const e1 = Math.exp(r1 * t)
    const e2 = Math.exp(r2 * t)
    return [c1 * e1 + c2 * e2, c1 * r1 * e1 + c2 * r2 * e2]
  }

  const stop = () => {
    running = false
    if (frameID) globalThis.cancelAnimationFrame?.(frameID)
    frameID = 0
  }

  const step = (timestamp: number) => {
    frameID = 0
    if (!running) return
    lastTimestamp = timestamp
    const [x, v] = evaluate((timestamp - startTime) / 1000)
    if (Math.abs(x) <= restDelta && Math.abs(v) <= restSpeed) {
      output.value = target
      stop()
      return
    }
    output.value = target + x
    frameID = globalThis.requestAnimationFrame(step)
  }

  watch(read, (next) => {
    if (next === target) return
    if (reducedMotion) {
      target = next
      output.value = next
      stop()
      return
    }
    if (running) {
      const [x, v] = evaluate((lastTimestamp - startTime) / 1000)
      offset = target + x - next
      velocity = v
    } else {
      offset = output.value - next
      velocity = 0
    }
    target = next
    startTime = lastTimestamp
    if (Math.abs(offset) <= restDelta && Math.abs(velocity) <= restSpeed) {
      output.value = target
      stop()
      return
    }
    if (!running) {
      const request = globalThis.requestAnimationFrame
      if (typeof request !== 'function') {
        throw new Error('spring requires requestAnimationFrame (a running vuedraw window)')
      }
      running = true
      let first = true
      const begin = (timestamp: number) => {
        if (first) {
          first = false
          startTime = timestamp
          lastTimestamp = timestamp
        }
        step(timestamp)
      }
      frameID = request(begin)
    }
  })

  if (getCurrentScope()) onScopeDispose(stop)
  return readonly(output)
}