/** Flat Canvas op codes, shared with packages/components/src/canvas.ts. */
export const CanvasOp = {
  fillRect: 1,
  strokeRect: 2,
  clearRect: 3,
  fill: 4,
  stroke: 5,
  fillText: 6,
  drawImage: 7,
  clip: 8,
}

const caps = ['butt', 'round', 'square']
const joins = ['miter', 'round', 'bevel']

/**
 * Walks one flat op array the same way internal/host/canvaspayload.go does.
 * @param {string[]} strings
 * @param {number[]} op
 */
export function viewOp(strings, op) {
  let i = 0
  const next = () => (i < op.length ? op[i++] : 0)
  const text = (index) => (index >= 0 && index < strings.length ? strings[index] : '')
  const code = next()
  const x = next()
  const y = next()
  const w = next()
  const h = next()
  const styleIndex = next()
  let alpha = next()
  const tf = [next(), next(), next(), next(), next(), next()]
  let style = { color: '' }
  if (styleIndex >= 0) style = { color: text(styleIndex) }
  else if (styleIndex < -1.5) {
    const radial = next() === 1
    if (radial) {
      style = {
        gradient: {
          radial: true,
          x0: next(), y0: next(), r0: next(),
          x1: next(), y1: next(), r1: next(),
          stops: readStops(next, text),
        },
      }
    } else {
      style = {
        gradient: {
          radial: false,
          x0: next(), y0: next(),
          x1: next(), y1: next(),
          stops: readStops(next, text),
        },
      }
    }
  }
  const view = { code, x, y, w, h, style, alpha, tf, path: [], dash: [], clip: [] }
  if (code === CanvasOp.strokeRect || code === CanvasOp.stroke) {
    view.lineWidth = next()
    view.miterLimit = next()
    view.lineCap = caps[next()] || 'butt'
    view.lineJoin = joins[next()] || 'miter'
    if (code === CanvasOp.stroke) view.path = readPath(next)
  } else if (code === CanvasOp.fill || code === CanvasOp.clip) {
    view.rule = next() === 1 ? 'evenodd' : 'nonzero'
    view.path = readPath(next)
  } else if (code === CanvasOp.fillText) {
    view.text = text(next())
    view.fontSize = next()
    view.fontWeight = next()
  } else if (code === CanvasOp.drawImage) {
    view.src = text(next())
    view.srcRect = [next(), next(), next(), next()]
  }
  const hasClip = next() === 1
  const dashCount = next()
  for (let n = 0; n < dashCount; n++) view.dash.push(next())
  if (hasClip) view.clip = readPath(next)
  if (view.alpha === 0) view.alpha = 1
  return view
}

function readStops(next, text) {
  const count = next()
  const stops = []
  for (let i = 0; i < count; i++) stops.push({ offset: next(), color: text(next()) })
  return stops
}

function readPath(next) {
  const count = next()
  const names = ['M', 'L', 'C', 'Q', 'A', 'Z']
  const path = []
  for (let n = 0; n < count; n++) {
    const code = next()
    const size = next()
    const points = []
    for (let k = 0; k < size; k++) points.push(next())
    path.push({ t: names[code] || 'M', p: points })
  }
  return path
}

function applyStyle(ctx, style) {
  if (style.gradient) {
    const g = style.gradient
    const grad = g.radial
      ? ctx.createRadialGradient(g.x0, g.y0, g.r0, g.x1, g.y1, g.r1)
      : ctx.createLinearGradient(g.x0, g.y0, g.x1, g.y1)
    for (const stop of g.stops) grad.addColorStop(stop.offset, stop.color)
    return grad
  }
  return style.color || '#000000'
}

function tracePath(ctx, path) {
  ctx.beginPath()
  for (const seg of path) {
    const p = seg.p
    if (seg.t === 'M') ctx.moveTo(p[0], p[1])
    else if (seg.t === 'L') ctx.lineTo(p[0], p[1])
    else if (seg.t === 'C') ctx.bezierCurveTo(p[0], p[1], p[2], p[3], p[4], p[5])
    else if (seg.t === 'Q') ctx.quadraticCurveTo(p[0], p[1], p[2], p[3])
    else if (seg.t === 'A') {
      const [cx, cy, radius, start, end, ccw] = p
      ctx.arc(cx, cy, radius, start, end, ccw === 1)
    } else if (seg.t === 'Z') ctx.closePath()
  }
}

/**
 * Applies the op transform the same way the desktop host does:
 * user-space matrix multiplied by the display scale (devicePixelRatio).
 * @see internal/host/canvas.go newCanvasTransform
 */
function withOpState(ctx, view, scale, draw) {
  const s = scale > 0 ? scale : 1
  ctx.save()
  try {
    ctx.globalAlpha = view.alpha
    ctx.setTransform(
      view.tf[0] * s, view.tf[1] * s,
      view.tf[2] * s, view.tf[3] * s,
      view.tf[4] * s, view.tf[5] * s,
    )
    if (view.clip.length) {
      tracePath(ctx, view.clip)
      ctx.clip()
    }
    if (view.dash.length) ctx.setLineDash(view.dash)
    draw()
  } finally {
    ctx.restore()
  }
}

/**
 * Paints one decoded op onto a Canvas2D context.
 * @param {CanvasRenderingContext2D} ctx
 * @param {ReturnType<typeof viewOp>} view
 * @param {(src: string) => CanvasImageSource | null | undefined} resolveImage
 * @param {number} [scale=1] display scale (devicePixelRatio), matching host rasterize
 */
export function paintOp(ctx, view, resolveImage = () => null, scale = 1) {
  if (view.code === CanvasOp.clip) return
  withOpState(ctx, view, scale, () => {
    if (view.code === CanvasOp.fillRect) {
      ctx.fillStyle = applyStyle(ctx, view.style)
      ctx.fillRect(view.x, view.y, view.w, view.h)
    } else if (view.code === CanvasOp.clearRect) {
      ctx.clearRect(view.x, view.y, view.w, view.h)
    } else if (view.code === CanvasOp.strokeRect) {
      ctx.strokeStyle = applyStyle(ctx, view.style)
      ctx.lineWidth = view.lineWidth
      ctx.miterLimit = view.miterLimit
      ctx.lineCap = view.lineCap
      ctx.lineJoin = view.lineJoin
      ctx.strokeRect(view.x, view.y, view.w, view.h)
    } else if (view.code === CanvasOp.fill) {
      ctx.fillStyle = applyStyle(ctx, view.style)
      tracePath(ctx, view.path)
      ctx.fill(view.rule)
    } else if (view.code === CanvasOp.stroke) {
      ctx.strokeStyle = applyStyle(ctx, view.style)
      ctx.lineWidth = view.lineWidth
      ctx.miterLimit = view.miterLimit
      ctx.lineCap = view.lineCap
      ctx.lineJoin = view.lineJoin
      tracePath(ctx, view.path)
      ctx.stroke()
    } else if (view.code === CanvasOp.fillText) {
      ctx.fillStyle = applyStyle(ctx, view.style)
      ctx.font = `${view.fontWeight || 400} ${view.fontSize || 13}px system-ui, "Segoe UI", "Microsoft YaHei", sans-serif`
      ctx.textBaseline = 'alphabetic'
      ctx.fillText(view.text || '', view.x, view.y)
    } else if (view.code === CanvasOp.drawImage) {
      const image = resolveImage(view.src)
      if (!image) return
      const [sx, sy, sw, sh] = view.srcRect
      if (sw > 0 && sh > 0) ctx.drawImage(image, sx, sy, sw, sh, view.x, view.y, view.w, view.h)
      else ctx.drawImage(image, view.x, view.y, view.w, view.h)
    }
  })
}

/**
 * Replays a canvas recording onto ctx. Returns false when an embedded
 * drawImage source is still loading (caller should present again later).
 * @param {number} [scale=1] display scale applied to each op transform
 */
export function replayPayload(ctx, payload, resolveImage = () => null, scale = 1) {
  let ready = true
  for (const raw of payload.o || []) {
    const view = viewOp(payload.s || [], raw)
    if (view.code === CanvasOp.drawImage && view.src && !resolveImage(view.src)) ready = false
    paintOp(ctx, view, resolveImage, scale)
  }
  return ready
}

/**
 * Offscreen buffers for append-mode canvases, keyed by owner id.
 * Logical size is payload.w/h; bitmap size is ceil(logical * dpr).
 * @type {Map<number, { canvas: HTMLCanvasElement, ctx: CanvasRenderingContext2D, w: number, h: number, bw: number, bh: number, dpr: number, v: number }>}
 */
const layers = new Map()

function displayScale(scale) {
  if (typeof scale === 'number' && scale > 0) return scale
  if (typeof window !== 'undefined' && window.devicePixelRatio > 0) return window.devicePixelRatio
  return 1
}

/**
 * Rasterizes a layout canvas command into an offscreen bitmap at the display
 * scale (matching desktop host rasterizeCanvas) and draws it onto the page
 * presenter context at the command's CSS-pixel box.
 * @param {number} [scale] devicePixelRatio; defaults to window.devicePixelRatio
 * @returns {boolean} false when an image source is still loading
 */
export function presentCanvasCommand(ctx, command, resolveImage = () => null, scale) {
  let payload
  try {
    payload = typeof command.canvas === 'string' ? JSON.parse(command.canvas) : command.canvas
  } catch {
    return true
  }
  if (!payload || !(payload.w > 0) || !(payload.h > 0)) return true
  const dpr = displayScale(scale)
  const bw = Math.max(1, Math.ceil(payload.w * dpr))
  const bh = Math.max(1, Math.ceil(payload.h * dpr))
  const owner = command.owner || 0
  let layer = layers.get(owner)
  if (!layer || layer.w !== payload.w || layer.h !== payload.h || layer.dpr !== dpr) {
    const canvas = document.createElement('canvas')
    canvas.width = bw
    canvas.height = bh
    layer = { canvas, ctx: canvas.getContext('2d'), w: payload.w, h: payload.h, bw, bh, dpr, v: -1 }
    layers.set(owner, layer)
  }
  // Non-append recordings replace the bitmap; append mode paints only the
  // new ops onto whatever the previous frame left in the offscreen layer.
  if (payload.a !== true) {
    layer.ctx.setTransform(1, 0, 0, 1, 0, 0)
    layer.ctx.clearRect(0, 0, layer.bw, layer.bh)
  }
  const ready = replayPayload(layer.ctx, payload, resolveImage, dpr)
  layer.v = payload.v
  const width = command.width > 0 ? command.width : payload.w
  const height = command.height > 0 ? command.height : payload.h
  ctx.drawImage(layer.canvas, command.x, command.y, width, height)
  return ready
}

/** Drops offscreen layers that no longer appear in the frame. */
export function pruneCanvasLayers(owners) {
  const keep = new Set(owners)
  for (const owner of layers.keys()) {
    if (!keep.has(owner)) layers.delete(owner)
  }
}

export function resetCanvasLayers() {
  layers.clear()
}
