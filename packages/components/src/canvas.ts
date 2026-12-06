import { defineComponent, h, onMounted, ref, watch, watchEffect, type PropType } from '@vue/runtime-core'
import type { HostElement } from '@vuedraw/renderer-interface'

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
  fillStyle: CanvasStyle
  strokeStyle: CanvasStyle
  lineDash: number[]
  clip: CanvasSegment[] | null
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
    lineDash: [],
    clip: null,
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

/** Op codes shared with the Go decoder in internal/host/canvaspayload.go. */
export const CanvasOp = {
  fillRect: 1,
  strokeRect: 2,
  clearRect: 3,
  fill: 4,
  stroke: 5,
  fillText: 6,
  drawImage: 7,
  clip: 8,
} as const

export type CanvasGradient =
  | { kind: 'linear'; x0: number; y0: number; x1: number; y1: number; stops: CanvasGradientStop[] }
  | { kind: 'radial'; x0: number; y0: number; r0: number; x1: number; y1: number; r1: number; stops: CanvasGradientStop[] }

export interface CanvasGradientStop {
  offset: number
  color: string
}

export type CanvasStyle = string | CanvasGradient

const segmentCode: Record<CanvasSegment['t'], number> = { M: 0, L: 1, C: 2, Q: 3, A: 4, Z: 5 }

/**
 * Records Canvas2D-style drawing into a command list the native host
 * rasterizes. Supported: rect fills/strokes/clears, paths (lines, beziers,
 * arcs) filled by nonzero/evenodd and stroked with butt/round/square caps
 * and round/bevel/miter joins, fillText, drawImage of already-loaded
 * images, affine transforms, save/restore and globalAlpha. Text ignores
 * rotation and shear; it is placed and sized by the transform.
 */
export class CanvasContext2D {
  ops: number[][] = []
  path: CanvasSegment[] = []
  current: [number, number] | null = null
  subpathStart: [number, number] | null = null
  state: CanvasState = initialState()
  stack: CanvasState[] = []
  strings: string[] = []
  /**
   * Draws onto what the canvas already holds instead of redrawing from a
   * cleared bitmap: a stroke that grows every frame then costs only its
   * new segments. Set before reset, cleared by reset.
   */
  append = false

  intern(value: string): number {
    const index = this.strings.indexOf(value)
    if (index >= 0) return index
    this.strings.push(value)
    return this.strings.length - 1
  }

  /** Prefix shared by every op: code, box, color, alpha, transform. */
  head(code: number, x: number, y: number, w: number, h: number, color: CanvasStyle | ''): number[] {
    const tf = this.state.transform
    const plain = typeof color === 'string' ? color : ''
    return [
      code, x, y, w, h, plain ? this.intern(plain) : typeof color === 'string' ? -1 : -2,
      this.state.globalAlpha,
      tf[0], tf[1], tf[2], tf[3], tf[4], tf[5],
    ]
  }

  /** Appends a gradient's geometry and stops to an op whose style is -2. */
  appendStyle(op: number[], style: CanvasStyle): void {
    if (typeof style === 'string') return
    if (style.kind === 'linear') {
      op.push(0, style.x0, style.y0, style.x1, style.y1)
    } else {
      op.push(1, style.x0, style.y0, style.r0, style.x1, style.y1, style.r1)
    }
    op.push(style.stops.length)
    for (const stop of style.stops) op.push(stop.offset, this.intern(stop.color))
  }

  /** Appends the current clip path and dash pattern, which ops carry. */
  appendDecor(op: number[]): void {
    const clip = this.state.clip
    op.push(clip ? 1 : 0, this.state.lineDash.length)
    for (const value of this.state.lineDash) op.push(value)
    if (clip) {
      op.push(clip.length)
      for (const segment of clip) {
        op.push(segmentCode[segment.t], segment.p.length)
        for (const value of segment.p) op.push(value)
      }
    }
  }

  appendPath(op: number[]): void {
    op.push(this.path.length)
    for (const segment of this.path) {
      op.push(segmentCode[segment.t], segment.p.length)
      for (const value of segment.p) op.push(value)
    }
  }

  get fillStyle(): CanvasStyle { return this.state.fillStyle }
  set fillStyle(value: CanvasStyle) { this.state.fillStyle = value }
  get strokeStyle(): CanvasStyle { return this.state.strokeStyle }
  set strokeStyle(value: CanvasStyle) { this.state.strokeStyle = value }
  get lineDash(): number[] { return this.state.lineDash }
  set lineDash(value: number[]) { this.state.lineDash = value.slice() }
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

  /** A linear gradient in user space, for fillStyle, strokeStyle or a fill. */
  createLinearGradient(x0: number, y0: number, x1: number, y1: number): CanvasGradient {
    return { kind: 'linear', x0, y0, x1, y1, stops: [] }
  }

  /** A radial gradient between two circles, as Canvas2D's createRadialGradient. */
  createRadialGradient(x0: number, y0: number, r0: number, x1: number, y1: number, r1: number): CanvasGradient {
    return { kind: 'radial', x0, y0, r0, x1, y1, r1, stops: [] }
  }

  /** Adds a color stop, as CanvasGradient.addColorStop. */
  addColorStop(gradient: CanvasGradient, offset: number, color: string): void {
    gradient.stops.push({ offset: Math.min(1, Math.max(0, offset)), color })
    gradient.stops.sort((a, b) => a.offset - b.offset)
  }

  /** Dashes strokes with the given pattern, as Canvas2D's setLineDash. */
  setLineDash(segments: number[]): void {
    this.state.lineDash = segments.slice()
  }

  /**
   * Intersects the following drawing with the current path, as Canvas2D's
   * clip: the path is taken in user space and stays while the state does.
   */
  clip(rule: CanvasFillRule = 'nonzero'): void {
    if (this.path.length === 0) return
    const op = this.head(CanvasOp.clip, 0, 0, 0, 0, '')
    op.push(rule === 'evenodd' ? 1 : 0)
    this.appendPath(op)
    this.appendDecor(op)
    this.ops.push(op)
    this.state.clip = this.path.slice()
  }

  save(): void {
    this.stack.push({
      ...this.state,
      transform: [...this.state.transform] as Matrix,
      lineDash: this.state.lineDash.slice(),
      clip: this.state.clip ? this.state.clip.slice() : null,
    })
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
    const op = this.head(CanvasOp.fill, 0, 0, 0, 0, this.state.fillStyle)
    op.push(rule === 'evenodd' ? 1 : 0)
    this.appendPath(op)
    this.appendStyle(op, this.state.fillStyle)
    this.appendDecor(op)
    this.ops.push(op)
  }

  stroke(): void {
    if (this.path.length === 0 || this.state.lineWidth <= 0) return
    const op = this.head(CanvasOp.stroke, 0, 0, 0, 0, this.state.strokeStyle)
    op.push(this.state.lineWidth, this.state.miterLimit, lineCapCode(this.state.lineCap), lineJoinCode(this.state.lineJoin))
    this.appendPath(op)
    this.appendStyle(op, this.state.strokeStyle)
    this.appendDecor(op)
    this.ops.push(op)
  }

  fillRect(x: number, y: number, w: number, h: number): void {
    const op = this.head(CanvasOp.fillRect, x, y, w, h, this.state.fillStyle)
    this.appendStyle(op, this.state.fillStyle)
    this.appendDecor(op)
    this.ops.push(op)
  }

  strokeRect(x: number, y: number, w: number, h: number): void {
    if (this.state.lineWidth <= 0) return
    const op = this.head(CanvasOp.strokeRect, x, y, w, h, this.state.strokeStyle)
    op.push(this.state.lineWidth, this.state.miterLimit, lineCapCode(this.state.lineCap), lineJoinCode(this.state.lineJoin))
    this.appendStyle(op, this.state.strokeStyle)
    this.appendDecor(op)
    this.ops.push(op)
  }

  clearRect(x: number, y: number, w: number, h: number): void {
    const op = this.head(CanvasOp.clearRect, x, y, w, h, '')
    this.appendDecor(op)
    this.ops.push(op)
  }

  fillText(text: string, x: number, y: number): void {
    if (!text) return
    const op = this.head(CanvasOp.fillText, x, y, 0, 0, this.state.fillStyle)
    op.push(this.intern(text), this.state.fontSize, this.state.fontWeight)
    this.appendStyle(op, this.state.fillStyle)
    this.appendDecor(op)
    this.ops.push(op)
  }

  /**
   * Draws an image already loaded by the host (via Image or image.load),
   * wholly, or the `sx, sy, sw, sh` part of it, as Canvas2D's drawImage.
   */
  drawImage(src: string, x: number, y: number, w: number, h: number): void
  drawImage(src: string, sx: number, sy: number, sw: number, sh: number, x: number, y: number, w: number, h: number): void
  drawImage(src: string, a: number, b: number, c: number, d: number, e?: number, f?: number, g?: number, h?: number): void {
    if (!src) return
    const source = e === undefined
      ? [0, 0, 0, 0]
      : [a, b, c, d]
    const dest = e === undefined ? [a, b, c, d] : [e, f!, g!, h!]
    if (dest[2]! <= 0 || dest[3]! <= 0) return
    const op = this.head(CanvasOp.drawImage, dest[0]!, dest[1]!, dest[2]!, dest[3]!, '')
    op.push(this.intern(src), source[0]!, source[1]!, source[2]!, source[3]!)
    this.appendDecor(op)
    this.ops.push(op)
  }

  /** Drops all recorded commands and resets the drawing state. */
  reset(): void {
    this.ops = []
    this.strings = []
    this.beginPath()
    this.state = initialState()
    this.stack = []
  }

  /** The recorded commands as compact JSON: numbers only, strings in a table. */
  serialize(): string {
    return this.append
      ? JSON.stringify({ a: true, s: this.strings, o: this.ops })
      : JSON.stringify({ s: this.strings, o: this.ops })
  }

  /** True when nothing has been recorded since the last reset. */
  get empty(): boolean {
    return this.ops.length === 0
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
    const element = ref<HostElement | null>(null)
    let lastBody = ''
    let lastSize = ''
    let version = 0
    let published = ''
    let publishedID = 0

    // Recordings go to the host out of band, keyed by node id, so a canvas
    // that changes every frame never re-serializes the tree: the host
    // rebuilds its commands from the tree it already holds. serialize() is
    // the costly part of a frame, so it runs only when the recorded
    // commands differ from the ones already published.
    const redraw = (): void => {
      const id = element.value?.id
      if (id == null) return
      if (context.empty) {
        if (published !== '') {
          published = ''
          lastBody = ''
          lastSize = ''
          publishedID = id
          publishCanvas(id, '')
        }
        return
      }
      const size = `${props.width}x${props.height}`
      const body = context.serialize()
      if (body === lastBody && size === lastSize && id === publishedID) return
      publishedID = id
      lastBody = body
      lastSize = size
      version += 1
      published = `{"w":${props.width},"h":${props.height},"v":${version},` + body.slice(1)
      publishCanvas(id, published)
    }

    // watchEffect tracks reactive reads inside the draw callback too, so
    // state read there re-records the drawing without a parent re-render.
    watchEffect(() => {
      if (!props.draw) return
      context.reset()
      props.draw(context)
      redraw()
    })
    // The node id only exists once the element is mounted, and changes on
    // remount: publish again then.
    watch(element, () => redraw(), { flush: 'post' })
    onMounted(() => redraw())

    expose({ context, redraw, reset: () => { context.reset(); redraw() } })

    return () => h('canvas', {
      ref: element,
      style: { width: props.width, height: props.height, flexShrink: 0 },
    })
  },
})
/** Publishes a recording to the host, skipping the tree round trip. */
function publishCanvas(id: number, payload: string): void {
  const bridge = (globalThis as { __vuedrawNative?: { setCanvas?(id: number, payload: string): void } }).__vuedrawNative
  bridge?.setCanvas?.(id, payload)
}

function lineCapCode(cap: CanvasLineCap): number {
  return cap === 'round' ? 1 : cap === 'square' ? 2 : 0
}

function lineJoinCode(join: CanvasLineJoin): number {
  return join === 'round' ? 1 : join === 'bevel' ? 2 : 0
}
