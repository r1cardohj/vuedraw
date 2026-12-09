import { presentCanvasCommand, pruneCanvasLayers } from './canvas-replay.js'

const contexts = new Map()
const lastFrames = new Map()
const imageCache = new Map()
const imagePending = new Set()

function fontSpec(command) {
  const weight = typeof command.fontWeight === 'number' ? command.fontWeight : 400
  return `${weight} ${command.fontSize}px system-ui, "Segoe UI", "Microsoft YaHei", sans-serif`
}

function roundedRectPath(ctx, command, spread = 0) {
  const radii = command.radii && command.radii.some((r) => r > 0)
    ? command.radii.map((r) => r + spread)
    : [command.radius + spread, command.radius + spread, command.radius + spread, command.radius + spread]
  ctx.beginPath()
  ctx.roundRect(
    command.x - spread,
    command.y - spread,
    command.width + 2 * spread,
    command.height + 2 * spread,
    radii,
  )
}

function resolveImage(src) {
  if (!src) return null
  if (imageCache.has(src)) return imageCache.get(src)
  if (imagePending.has(src)) return null
  imagePending.add(src)
  const image = new Image()
  image.decoding = 'async'
  image.onload = () => {
    imageCache.set(src, image)
    imagePending.delete(src)
    for (const [canvasID, json] of lastFrames) {
      window.vuedrawPresent(canvasID, json)
    }
  }
  image.onerror = () => {
    imagePending.delete(src)
  }
  image.src = src
  return null
}

function drawCommand(ctx, command, dpr = 1) {
  ctx.save()
  try {
    if (command.clip) {
      ctx.beginPath()
      ctx.rect(command.clip.x, command.clip.y, command.clip.width, command.clip.height)
      ctx.clip()
    }
    if (command.kind === 'rect') {
      roundedRectPath(ctx, command)
      ctx.fillStyle = command.color || '#00000000'
      ctx.fill()
      if (command.borderWidth > 0 && command.borderColor) {
        ctx.strokeStyle = command.borderColor
        ctx.lineWidth = command.borderWidth
        ctx.stroke()
      }
    } else if (command.kind === 'shadow') {
      const [offsetX, offsetY, blur, spread] = command.shadow
      ctx.shadowColor = command.color
      ctx.shadowBlur = blur
      ctx.shadowOffsetX = offsetX
      ctx.shadowOffsetY = offsetY
      roundedRectPath(ctx, command, spread)
      ctx.fillStyle = command.color
      ctx.fill()
    } else if (command.kind === 'text') {
      ctx.font = fontSpec(command)
      ctx.fillStyle = command.color || '#111827'
      ctx.textBaseline = 'alphabetic'
      ctx.fillText(command.text, command.x, command.y)
    } else if (command.kind === 'canvas') {
      // Offscreen replay must use the same DPR as the page backing store;
      // otherwise a 1× bitmap is upscaled under setTransform(dpr) and strokes
      // (e.g. CheckBox ✓) look soft/crooked on Retina. Desktop host already
      // rasterizes at renderer.scale — see internal/host/canvas.go.
      presentCanvasCommand(ctx, command, resolveImage, dpr)
    } else if (command.kind === 'image') {
      const image = resolveImage(command.src)
      if (image && command.width > 0 && command.height > 0) {
        if (command.radius > 0 || (command.radii && command.radii.some((r) => r > 0))) {
          roundedRectPath(ctx, command)
          ctx.clip()
        }
        ctx.drawImage(image, command.x, command.y, command.width, command.height)
      }
    }
  } finally {
    ctx.restore()
  }
}

const measureCtx = document.createElement('canvas').getContext('2d')
window.vuedrawMeasureRuns = (text, size, weight) => {
  measureCtx.font = `${weight} ${size}px system-ui, "Segoe UI", "Microsoft YaHei", sans-serif`
  const widths = []
  let prefix = ''
  for (const rune of text) {
    prefix += rune
    widths.push(measureCtx.measureText(prefix).width)
  }
  return JSON.stringify(widths)
}

window.vuedrawPresent = (canvasID, json) => {
  const ctx = contexts.get(canvasID)
  if (!ctx) return
  const canvas = ctx.canvas
  const dpr = window.devicePixelRatio || 1
  const cssWidth = canvas.clientWidth || canvas.width / dpr
  const cssHeight = canvas.clientHeight || canvas.height / dpr
  // Layout coordinates are CSS pixels; scale the backing store for sharp Retina output.
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
  const frame = JSON.parse(json)
  lastFrames.set(canvasID, json)
  ctx.fillStyle = '#ffffff'
  ctx.fillRect(0, 0, cssWidth, cssHeight)
  const canvasOwners = []
  for (const command of frame.commands) {
    if (command.kind === 'canvas' && command.owner) canvasOwners.push(command.owner)
    drawCommand(ctx, command, dpr)
  }
  pruneCanvasLayers(canvasOwners)
  if (frame.caret) {
    ctx.fillStyle = '#007aff'
    ctx.fillRect(frame.caret.x, frame.caret.y, 1.5, frame.caret.height)
  }
}

let wasmReady

export function ensureWasm() {
  wasmReady ||= (async () => {
    const go = new Go()
    const { instance } = await WebAssembly.instantiateStreaming(
      fetch('vuedraw.wasm'),
      go.importObject,
    )
    go.run(instance)
  })()
  return wasmReady
}

export async function mount(canvasID, bundle, globals = {}) {
  const canvas = document.getElementById(canvasID)
  if (!canvas || contexts.has(canvasID)) return
  contexts.set(canvasID, canvas.getContext('2d'))
  await ensureWasm()
  const source = await (await fetch(bundle)).text()
  const prelude = Object.entries(globals)
    .map(([key, value]) => `globalThis.${key} = ${JSON.stringify(value)};`)
    .join('\n')
  window.vuedrawBoot(canvasID, `${prelude}\n${source}`)
}
