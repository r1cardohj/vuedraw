import { defineComponent, h, ref, watchEffect, type PropType } from '@vue/runtime-core'

export type CanvasFillRule = 'nonzero' | 'evenodd'
export type CanvasLineCap = 'butt' | 'round' | 'square'
export type CanvasLineJoin = 'round' | 'bevel' | 'miter'

/** Path segment: M/L point pairs, C cubic control+end points, Q quadratic, A arc, Z close. */
export interface CanvasSegment {
  t: 'M' | 'L' | 'C' | 'Q' | 'A' | 'Z'
  p: number[]
}

type Matrix = [number, number, number, number, number, number]

interface CanvasState {
  fillStyle: string
  strokeStyle: string
  lineWidth: number
  lineCap: CanvasLineCap
  lineJoin: CanvasLineJoin
  miterLimit: number
  globalAlpha: number
  fontSize: number
  fontWeight: number
  transform: Matrix
}

const identity = (): Matrix => [1, 0, 0, 1, 0, 0]

function multiply(m1: Matrix, m2: Matrix): Matrix {
  return [
    m1[0] * m2[0] + m1[2] * m2[1],
    m1[1] * m2[0] + m1[3] * m2[1],
    m1[0] * m2[2] + m1[2] * m2[3],
    m1[1] * m2[2] + m1[3] * m2[3],
    m1[0] * m2[4] + m1[2] * m2[5] + m1[4],
    m1[1] * m2[4] + m1[3] * m2[5] + m1[5],
  ]
}

function initialState(): CanvasState {
  return {
    fillStyle: '#000000',
    strokeStyle: '#000000',
    lineWidth: 1,
    lineCap: 'butt',
    lineJoin: 'miter',
    miterLimit: 10,
    globalAlpha: 1,
    fontSize: 13,
    fontWeight: 400,
    transform: identity(),
  }
}

/**
 * Records Canvas2D-style drawing into a command list the native host
 * rasterizes. Supported: rect fills/strokes/clears, paths (lines, beziers,
 * arcs) filled by nonzero/evenodd and stroked with butt/round/square caps
 * and round/bevel/miter joins, fillText, drawImage of already-loaded
 * images, affine transforms, save/restore and globalAlpha. Text ignores
 * rotation and shear; it is placed and sized by the transform.
 */
export class CanvasContext2D {
  ops: Record<string, unknown>[] = []
  path: CanvasSegment[] = []
  current: [number, number] | null = null
  subpathStart: [number, number] | null = null
  state: CanvasState = initialState()
  stack: CanvasState[] = []

  get fillStyle(): string { return this.state.fillStyle }
  set fillStyle(value: string) { this.state.fillStyle = value }
  get strokeStyle(): string { return this.state.strokeStyle }
  set strokeStyle(value: string) { this.state.strokeStyle = value }
  get lineWidth(): number { return this.state.lineWidth }
  set lineWidth(value: number) { this.state.lineWidth = value }
  get lineCap(): CanvasLineCap { return this.state.lineCap }
  set lineCap(value: CanvasLineCap) { this.state.lineCap = value }
  get lineJoin(): CanvasLineJoin { return this.state.lineJoin }
  set lineJoin(value: CanvasLineJoin) { this.state.lineJoin = value }
  get miterLimit(): number { return this.state.miterLimit }
  set miterLimit(value: number) { this.state.miterLimit = value }
  get globalAlpha(): number { return this.state.globalAlpha }
  set globalAlpha(value: number) { this.state.globalAlpha = Math.min(1, Math.max(0, value)) }
  get fontSize(): number { return this.state.fontSize }
  set fontSize(value: number) { this.state.fontSize = value }
  get fontWeight(): number { return this.state.fontWeight }
  set fontWeight(value: number) { this.state.fontWeight = value }

  save(): void {
    this.stack.push({ ...this.state, transform: [...this.state.transform] as Matrix })
  }

  restore(): void {
    const state = this.stack.pop()
    if (state) this.state = state
  }

  translate(x: number, y: number): void {
    this.state.transform = multiply(this.state.transform, [1, 0, 0, 1, x, y])
  }

  scale(x: number, y: number): void {
    this.state.transform = multiply(this.state.transform, [x, 0, 0, y, 0, 0])
  }

  rotate(angle: number): void {
    const c = Math.cos(angle)
    const s = Math.sin(angle)
    this.state.transform = multiply(this.state.transform, [c, s, -s, c, 0, 0])
  }

  transform(a: number, b: number, c: number, d: number, e: number, f: number): void {
    this.state.transform = multiply(this.state.transform, [a, b, c, d, e, f])
  }

  setTransform(a: number, b: number, c: number, d: number, e: number, f: number): void {
    this.state.transform = [a, b, c, d, e, f]
  }

  resetTransform(): void {
    this.state.transform = identity()
  }

  beginPath(): void {
    this.path = []
    this.current = null
    this.subpathStart = null
  }

  moveTo(x: number, y: number): void {
    this.path.push({ t: 'M', p: [x, y] })
    this.current = [x, y]
    this.subpathStart = [x, y]
  }

  lineTo(x: number, y: number): void {
    if (!this.current) this.moveTo(x, y)
    else {
      this.path.push({ t: 'L', p: [x, y] })
      this.current = [x, y]
    }
  }

  bezierCurveTo(cp1x: number, cp1y: number, cp2x: number, cp2y: number, x: number, y: number): void {
    if (!this.current) this.moveTo(cp1x, cp1y)
    this.path.push({ t: 'C', p: [cp1x, cp1y, cp2x, cp2y, x, y] })
    this.current = [x, y]
  }

  quadraticCurveTo(cpx: number, cpy: number, x: number, y: number): void {
    if (!this.current) this.moveTo(cpx, cpy)
    this.path.push({ t: 'Q', p: [cpx, cpy, x, y] })
    this.current = [x, y]
  }

  arc(cx: number, cy: number, radius: number, startAngle: number, endAngle: number, counterclockwise = false): void {
    if (radius < 0) throw new RangeError('arc radius must be non-negative')
    const startX = cx + radius * Math.cos(startAngle)
    const startY = cy + radius * Math.sin(startAngle)
    if (this.current) this.lineTo(startX, startY)
    else this.moveTo(startX, startY)
    this.path.push({ t: 'A', p: [cx, cy, radius, startAngle, endAngle, counterclockwise ? 1 : 0] })
    this.current = [cx + radius * Math.cos(endAngle), cy + radius * Math.sin(endAngle)]
  }

  rect(x: number, y: number, w: number, h: number): void {
    this.path.push({ t: 'M', p: [x, y] })
    this.path.push({ t: 'L', p: [x + w, y] })
    this.path.push({ t: 'L', p: [x + w, y + h] })
    this.path.push({ t: 'L', p: [x, y + h] })
    this.path.push({ t: 'Z', p: [] })
    this.current = [x, y]
    this.subpathStart = [x, y]
  }

  closePath(): void {
    if (this.subpathStart) {
      this.path.push({ t: 'Z', p: [] })
      this.current = [...this.subpathStart] as [number, number]
    }
  }

  fill(rule: CanvasFillRule = 'nonzero'): void {
    if (this.path.length === 0) return
    this.ops.push({
      op: 'fill', path: this.path, rule,
      color: this.state.fillStyle, alpha: this.state.globalAlpha, tf: this.state.transform,
    })
  }

  stroke(): void {
    if (this.path.length === 0 || this.state.lineWidth <= 0) return
    this.ops.push({
      op: 'stroke', path: this.path,
      color: this.state.strokeStyle, alpha: this.state.globalAlpha, tf: this.state.transform,
      lw: this.state.lineWidth, cap: this.state.lineCap, join: this.state.lineJoin, ml: this.state.miterLimit,
    })
  }

  fillRect(x: number, y: number, w: number, h: number): void {
    this.ops.push({ op: 'fillRect', x, y, w, h, color: this.state.fillStyle, alpha: this.state.globalAlpha, tf: this.state.transform })
  }

  strokeRect(x: number, y: number, w: number, h: number): void {
    if (this.state.lineWidth <= 0) return
    this.ops.push({
      op: 'strokeRect', x, y, w, h, color: this.state.strokeStyle, alpha: this.state.globalAlpha, tf: this.state.transform,
      lw: this.state.lineWidth, cap: this.state.lineCap, join: this.state.lineJoin, ml: this.state.miterLimit,
    })
  }

  clearRect(x: number, y: number, w: number, h: number): void {
    this.ops.push({ op: 'clearRect', x, y, w, h, tf: this.state.transform })
  }

  fillText(text: string, x: number, y: number): void {
    if (!text) return
    this.ops.push({
      op: 'fillText', text, x, y,
      color: this.state.fillStyle, alpha: this.state.globalAlpha, tf: this.state.transform,
      fs: this.state.fontSize, fw: this.state.fontWeight,
    })
  }

  /** Draws an image already loaded by the host (via Image or image.load). */
  drawImage(src: string, x: number, y: number, w: number, h: number): void {
    if (!src || w <= 0 || h <= 0) return
    this.ops.push({ op: 'drawImage', src, x, y, w, h, alpha: this.state.globalAlpha, tf: this.state.transform })
  }

  /** Drops all recorded commands and resets the drawing state. */
  reset(): void {
    this.ops = []
    this.beginPath()
    this.state = initialState()
    this.stack = []
  }

  /** The recorded commands as JSON, for comparing frames. */
  serialize(): string {
    return JSON.stringify(this.ops)
  }
}

/**
 * A bitmap drawn with a CanvasContext2D. Pass `draw` to re-record whenever
 * the component re-renders, or use the exposed `context` and `redraw()`
 * imperatively (e.g. in a requestAnimationFrame loop). Width and height
 * are logical pixels; the host rasterizes at the display scale.
 */
export const Canvas = defineComponent({
  name: 'VueDrawCanvas',
  props: {
    width: { type: Number, required: true },
    height: { type: Number, required: true },
    draw: { type: Function as PropType<(ctx: CanvasContext2D) => void>, default: null },
  },
  setup(props, { expose }) {
    const context = new CanvasContext2D()
    const payload = ref('')
    let lastFrame = ''
    let version = 0

    const redraw = (): void => {
      const ops = context.serialize()
      const frame = `${props.width}x${props.height}:${ops}`
      if (frame === lastFrame) return
      lastFrame = frame
      if (ops === '[]') {
        payload.value = ''
        return
      }
      version += 1
      payload.value = `{"w":${props.width},"h":${props.height},"v":${version},"ops":${ops}}`
    }

    // watchEffect tracks reactive reads inside the draw callback too, so
    // state read there re-records the drawing without a parent re-render.
    watchEffect(() => {
      context.reset()
      props.draw?.(context)
      redraw()
    })

    expose({ context, redraw, reset: () => { context.reset(); redraw() } })

    return () => h('canvas', {
      canvas: payload.value,
      style: { width: props.width, height: props.height, flexShrink: 0 },
    })
  },
})