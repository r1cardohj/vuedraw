const canvas = document.querySelector('#vuedraw')
const ctx = canvas.getContext('2d')
const status = document.querySelector('#status')

function fontSpec(command) {
  const weight = typeof command.fontWeight === 'number' ? command.fontWeight : 400
  return `${weight} ${command.fontSize}px system-ui, "Segoe UI", "Microsoft YaHei", sans-serif`
}

function roundedRectPath(command) {
  const radii = command.radii && command.radii.some((r) => r > 0)
    ? command.radii
    : [command.radius, command.radius, command.radius, command.radius]
  ctx.beginPath()
  ctx.roundRect(command.x, command.y, command.width, command.height, radii)
}

function drawCommand(command) {
  if (command.clip) {
    ctx.save()
    ctx.beginPath()
    ctx.rect(command.clip.x, command.clip.y, command.clip.width, command.clip.height)
    ctx.clip()
  }
  try {
    if (command.kind === 'rect') {
      roundedRectPath(command)
      ctx.fillStyle = command.color || '#00000000'
      ctx.fill()
      if (command.borderWidth > 0 && command.borderColor) {
        ctx.strokeStyle = command.borderColor
        ctx.lineWidth = command.borderWidth
        ctx.stroke()
      }
    } else if (command.kind === 'text') {
      ctx.font = fontSpec(command)
      ctx.fillStyle = command.color || '#111827'
      ctx.textBaseline = 'alphabetic'
      ctx.fillText(command.text, command.x, command.y)
    }
  } finally {
    if (command.clip) ctx.restore()
  }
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
  const source = await (await fetch('app.js')).text()
  window.vuedrawBoot(source)
  status.textContent = 'running: goja + internal/ui compiled to WASM, Canvas2D presenter'
}

boot().catch((error) => {
  status.textContent = `boot failed: ${error}`
  console.error(error)
})
