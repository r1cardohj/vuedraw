const canvas = document.querySelector('#vuedraw')
const ctx = canvas.getContext('2d')
const status = document.querySelector('#status')

function fontSpec(command) {
  const weight = typeof command.fontWeight === 'number' ? command.fontWeight : 400
  return `${weight} ${command.fontSize}px system-ui, "Segoe UI", "Microsoft YaHei", sans-serif`
}

function roundedRectPath(command, spread = 0) {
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

function drawCommand(command) {
  ctx.save()
  try {
    if (command.clip) {
      ctx.beginPath()
      ctx.rect(command.clip.x, command.clip.y, command.clip.width, command.clip.height)
      ctx.clip()
    }
    if (command.kind === 'rect') {
      roundedRectPath(command)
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
      roundedRectPath(command, spread)
      ctx.fillStyle = command.color
      ctx.fill()
    } else if (command.kind === 'text') {
      ctx.font = fontSpec(command)
      ctx.fillStyle = command.color || '#111827'
      ctx.textBaseline = 'alphabetic'
      ctx.fillText(command.text, command.x, command.y)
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

window.vuedrawPresent = (json) => {
  const frame = JSON.parse(json)
  ctx.fillStyle = '#ffffff'
  ctx.fillRect(0, 0, canvas.width, canvas.height)
  for (const command of frame.commands) drawCommand(command)
  if (frame.caret) {
    ctx.fillStyle = '#007aff'
    ctx.fillRect(frame.caret.x, frame.caret.y, 1.5, frame.caret.height)
  }
}

async function boot() {
  const go = new Go()
  const { instance } = await WebAssembly.instantiateStreaming(
    fetch('vuedraw.wasm'),
    go.importObject,
  )
  go.run(instance)
  const name = new URLSearchParams(location.search).get('app') || 'counter'
  document.title = `VueDraw WASM — ${name}`
  const source = await (await fetch(`bundles/${name}.js`)).text()
  window.vuedrawBoot(source)
  status.textContent = `running: ${name} — goja + internal/ui on WASM, Canvas2D presenter`
}

boot().catch((error) => {
  status.textContent = `boot failed: ${error}`
  console.error(error)
})
