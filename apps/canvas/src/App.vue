<template>
  <View class="page">
    <Text class="title">Canvas + ContextMenu</Text>
    <Text class="hint">Right-click (or Ctrl+click) either canvas to open its context menu.</Text>
    <View class="row">
      <ContextMenu :items="waveItems" @select="onWaveSelect">
        <View class="wavebox">
          <Canvas :width="660" :height="300" :draw="drawWaveBackground" />
          <View class="overlay">
            <Canvas ref="waveCanvas" :width="660" :height="300" />
          </View>
        </View>
      </ContextMenu>
      <ContextMenu :items="shapeItems" @select="onShapeSelect">
        <Canvas :width="300" :height="300" :draw="drawShapes" />
      </ContextMenu>
    </View>
    <ToastHost />
    <PopperHost />
  </View>
</template>

<script setup lang="ts">
import { computed, onKeydown, ref } from '@vuedraw/core'
import { onMounted, onScopeDispose } from '@vue/runtime-core'
import { showToast, type CanvasContext2D, type ContextMenuItem } from '@vuedraw/components'

const waveCanvas = ref<{ context: CanvasContext2D; redraw: () => void } | null>(null)
const paused = ref(false)
const seed = ref(0)

const waveItems = computed<ContextMenuItem[]>(() => [
  { label: paused.value ? 'Resume' : 'Pause', value: 'toggle' },
  { label: 'Reset phase', value: 'reset' },
  { separator: true },
  { label: 'About Canvas', value: 'about' },
])

const shapeItems: ContextMenuItem[] = [
  { label: 'Randomize colors', value: 'random' },
  { separator: true },
  { label: 'Show toast', value: 'toast', shortcut: '⌘T' },
]

function onWaveSelect(item: ContextMenuItem): void {
  if (item.value === 'toggle') setPaused(!paused.value)
  else if (item.value === 'reset') {
    phase = 0
    if (paused.value) drawOnce()
  }
  else if (item.value === 'about') showToast('Canvas commands rasterize natively and render as GPU textures')
}

function onShapeSelect(item: ContextMenuItem): void {
  if (item.value === 'random') seed.value += 1
  else if (item.value === 'toast') showToast('Hello from the shapes canvas')
}

const stopKeys = onKeydown((event) => {
  if (event.key === ' ') {
    setPaused(!paused.value)
    return true
  }
  return false
})
onScopeDispose(stopKeys)

let phase = 0
let last = 0
let lastDraw = 0
let frame = 0

function setPaused(value: boolean): void {
  paused.value = value
  if (value) {
    cancelAnimationFrame(frame)
    drawOnce()
  } else {
    last = 0
    frame = requestAnimationFrame(tick)
  }
}

function drawOnce(): void {
  const exposed = waveCanvas.value
  if (!exposed) return
  exposed.context.reset()
  drawWave(exposed.context, phase)
  exposed.redraw()
}

function drawWaveBackground(ctx: CanvasContext2D): void {
  const w = 660
  const h = 300
  ctx.fillStyle = '#0F172A'
  ctx.fillRect(0, 0, w, h)
  ctx.strokeStyle = '#1E293B'
  ctx.lineWidth = 1
  ctx.beginPath()
  for (let x = 60; x < w; x += 60) {
    ctx.moveTo(x, 0)
    ctx.lineTo(x, h)
  }
  for (let y = 50; y < h; y += 50) {
    ctx.moveTo(0, y)
    ctx.lineTo(w, y)
  }
  ctx.stroke()
  // Gradient wash behind the plot, dashed guides and a clipped sparkline.
  const wash = ctx.createLinearGradient(0, 0, 0, h)
  ctx.addColorStop(wash, 0, 'rgba(56, 189, 248, 0.22)')
  ctx.addColorStop(wash, 1, 'rgba(56, 189, 248, 0)')
  ctx.fillStyle = wash
  ctx.fillRect(0, 0, w, h)

  ctx.setLineDash([3, 5])
  ctx.strokeStyle = '#38BDF8AA'
  ctx.lineWidth = 1
  ctx.beginPath()
  ctx.moveTo(0, h / 2)
  ctx.lineTo(w, h / 2)
  ctx.stroke()
  ctx.setLineDash([])

  ctx.fillStyle = '#64748B'
  ctx.fontSize = 12
  ctx.fillText('native canvas · space to pause', 12, 22)
}

function drawWave(ctx: CanvasContext2D, t: number): void {
  const w = 660
  const h = 300
  const mid = h / 2
  const waveY = (x: number): number => mid + Math.sin(x * 0.02 + t) * 60 * Math.sin(x * 0.004 + t * 0.3)

  ctx.beginPath()
  ctx.moveTo(0, waveY(0))
  for (let x = 8; x <= w; x += 8) ctx.lineTo(x, waveY(x))
  ctx.lineTo(w, h)
  ctx.lineTo(0, h)
  ctx.closePath()
  ctx.fillStyle = 'rgba(56, 189, 248, 0.15)'
  ctx.fill()

  ctx.beginPath()
  ctx.moveTo(0, waveY(0))
  for (let x = 8; x <= w; x += 8) ctx.lineTo(x, waveY(x))
  ctx.strokeStyle = '#38BDF8'
  ctx.lineWidth = 2.5
  ctx.lineCap = 'round'
  ctx.lineJoin = 'round'
  ctx.stroke()

  const dotX = (t * 80) % w
  ctx.beginPath()
  ctx.arc(dotX, waveY(dotX), 6, 0, Math.PI * 2)
  ctx.fillStyle = '#FBBF24'
  ctx.fill()

  if (paused.value) {
    ctx.fillStyle = '#E2E8F0'
    ctx.fontSize = 20
    ctx.fontWeight = 600
    ctx.fillText('Paused', w / 2 - 34, mid - 80)
  }
}

const tick = (timestamp: number): void => {
  const dt = last ? Math.min(64, timestamp - last) : 16
  last = timestamp
  phase += dt * 0.002
  // Cap at ~60fps so high-refresh displays do not double the work.
  if (timestamp - lastDraw >= 15) {
    lastDraw = timestamp
    drawOnce()
  }
  frame = requestAnimationFrame(tick)
}

onMounted(() => { frame = requestAnimationFrame(tick) })
onScopeDispose(() => cancelAnimationFrame(frame))

const palettes = [
  ['#0A84FF', '#34C759', '#FF9F0A'],
  ['#FF375F', '#BF5AF2', '#64D2FF'],
  ['#30D158', '#FFD60A', '#FF453A'],
]

function drawShapes(ctx: CanvasContext2D): void {
  const palette = palettes[seed.value % palettes.length]!
  const a = palette[0]!
  const b = palette[1]!
  const c = palette[2]!
  ctx.fillStyle = '#FFFFFF'
  ctx.fillRect(0, 0, 300, 300)

  ctx.beginPath()
  ctx.arc(90, 90, 60, 0, Math.PI * 2)
  ctx.moveTo(120, 90)
  ctx.arc(90, 90, 30, 0, Math.PI * 2)
  ctx.fillStyle = a
  ctx.fill('evenodd')

  ctx.beginPath()
  for (let i = 0; i < 10; i++) {
    const angle = -Math.PI / 2 + (i * Math.PI) / 5
    const radius = i % 2 === 0 ? 58 : 24
    const x = 210 + radius * Math.cos(angle)
    const y = 90 + radius * Math.sin(angle)
    if (i === 0) ctx.moveTo(x, y)
    else ctx.lineTo(x, y)
  }
  ctx.closePath()
  ctx.fillStyle = b
  ctx.fill()
  ctx.strokeStyle = c
  ctx.lineWidth = 3
  ctx.lineJoin = 'round'
  ctx.stroke()

  ctx.beginPath()
  ctx.moveTo(30, 230)
  ctx.bezierCurveTo(90, 150, 210, 310, 270, 210)
  ctx.strokeStyle = a
  ctx.lineWidth = 4
  ctx.lineCap = 'round'
  ctx.stroke()

  ctx.fillStyle = '#3C3C4399'
  ctx.fontSize = 12
  ctx.fillText('evenodd donut · star · bezier', 30, 284)
}
</script>

<style>
.page {
  width: 100%;
  height: 100%;
  padding: 24px;
  background-color: #f3f4f6;
  flex-direction: column;
  gap: 14px;
}

.title {
  color: #111827;
  font-size: 24px;
  font-weight: 600;
}

.hint {
  color: #6b7280;
  font-size: 13px;
}

.row {
  flex-direction: row;
  gap: 24px;
}

.wavebox {
  flex-shrink: 0;
}

.overlay {
  position: absolute;
  top: 0;
  left: 0;
}
</style>