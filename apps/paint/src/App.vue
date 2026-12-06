<template>
  <View class="page">
    <View class="head">
      <Text class="title">Paint</Text>
      <Text class="hint">Draw with the pointer · right-click for the menu · ⌘Z undo</Text>
    </View>

    <View class="toolbar">
      <View
        v-for="c in colors"
        :key="c"
        class="swatch"
        :style="{ backgroundColor: c, borderColor: !eraser && color === c ? '#0A84FF' : '#00000000' }"
        @click="pickColor(c)"
      />
      <View class="divider" />
      <Switch :model-value="eraser" @update:model-value="eraser = $event" />
      <Text class="label">Eraser</Text>
      <View class="slider">
        <Slider :model-value="brush" :min="1" :max="24" @update:model-value="brush = $event" />
      </View>
      <Text class="label">{{ brush }}px</Text>
      <View class="divider" />
      <Button class="undo" @click="undo">Undo</Button>
      <View class="spacer" />
      <Text class="label">{{ strokes.length }} strokes</Text>
    </View>

    <ContextMenu :items="menuItems" @select="onMenu">
      <View
        class="board"
        @layout="onBoardLayout"
        @pointerdown="onDown"
        @pointermove="onMove"
        @pointerup="onUp"
      >
        <Canvas :width="boardW" :height="boardH" :draw="paintBackground" />
        <View class="overlay">
          <Canvas ref="ink" :width="boardW" :height="boardH" />
        </View>
      </View>
    </ContextMenu>

    <View class="status">
      <Text class="label">{{ cursor ? `${cursor.x}, ${cursor.y}` : '—' }}</Text>
      <View class="spacer" />
      <Text class="label">{{ eraser ? 'Eraser' : 'Brush' }} · {{ brush }}px</Text>
    </View>

    <ToastHost />
    <PopperHost />
  </View>
</template>

<script setup lang="ts">
import { computed, onKeydown, ref, shallowRef } from '@vuedraw/core'
import { onScopeDispose } from '@vue/runtime-core'
import { showToast, type CanvasContext2D, type ContextMenuItem } from '@vuedraw/components'
import type { HostPointerEvent, LayoutEvent } from '@vuedraw/renderer-interface'

const boardW = 984
const boardH = 536

interface Point { x: number; y: number }
interface Stroke { color: string; size: number; points: Point[] }

const colors = ['#1D1D1F', '#0A84FF', '#FF375F', '#34C759', '#FF9F0A', '#BF5AF2']

const strokes = shallowRef<Stroke[]>([])
const active = shallowRef<Stroke | null>(null)
const color = ref(colors[0]!)
const brush = ref(5)
const eraser = ref(false)
const grid = ref(true)
const cursor = ref<Point | null>(null)
const board = ref<{ x: number; y: number } | null>(null)
const ink = ref<{ context: CanvasContext2D; redraw: () => void } | null>(null)

function pickColor(c: string): void {
  color.value = c
  eraser.value = false
}

function undo(): void {
  if (strokes.value.length === 0) return
  strokes.value = strokes.value.slice(0, -1)
  active.value = null
  repaintInk()
}

function clear(): void {
  strokes.value = []
  active.value = null
  repaintInk()
}

const menuItems = computed<ContextMenuItem[]>(() => [
  { label: 'Undo', value: 'undo', shortcut: '⌘Z', disabled: strokes.value.length === 0 },
  { label: 'Clear canvas', value: 'clear', disabled: strokes.value.length === 0 },
  { separator: true },
  { label: grid.value ? 'Hide grid' : 'Show grid', value: 'grid' },
  { separator: true },
  { label: 'About Paint', value: 'about' },
])

function onMenu(item: ContextMenuItem): void {
  if (item.value === 'undo') undo()
  else if (item.value === 'clear') clear()
  else if (item.value === 'grid') grid.value = !grid.value
  else if (item.value === 'about') showToast('Every stroke is a native canvas path, rasterized on the GPU')
}

const stopKeys = onKeydown((event) => {
  if (event.metaKey && event.key === 'z') {
    undo()
    return true
  }
  return false
})
onScopeDispose(stopKeys)

function onBoardLayout(event: LayoutEvent): void {
  board.value = { x: event.x, y: event.y }
}

function local(event: HostPointerEvent): Point | null {
  const origin = board.value
  if (!origin) return null
  return { x: event.x - origin.x, y: event.y - origin.y }
}

function onDown(event: HostPointerEvent): void {
  const p = local(event)
  if (!p) return
  if (active.value) commit()
  active.value = {
    color: eraser.value ? '#FFFFFF' : color.value,
    size: eraser.value ? brush.value * 2 : brush.value,
    points: [p],
  }
  appendDot(p, active.value.color, active.value.size)
}

function onMove(event: HostPointerEvent): void {
  const p = local(event)
  if (!p) return
  cursor.value = { x: Math.round(p.x), y: Math.round(p.y) }
  const stroke = active.value
  if (!stroke) return
  const last = stroke.points[stroke.points.length - 1]!
  if (Math.hypot(p.x - last.x, p.y - last.y) < 1) return
  stroke.points.push(p)
  appendSegment(stroke, stroke.points.length - 2)
}

function onUp(): void {
  commit()
}

function commit(): void {
  const stroke = active.value
  if (!stroke) return
  active.value = null
  strokes.value = [...strokes.value, stroke]
}

/** Draws onto the ink layer already rendered, so a stroke costs its new part. */
function inkLayer(mode: 'append' | 'replace', paint: (ctx: CanvasContext2D) => void): void {
  const exposed = ink.value
  if (!exposed) return
  const ctx = exposed.context
  ctx.append = mode === 'append'
  ctx.reset()
  paint(ctx)
  exposed.redraw()
}

function appendDot(p: Point, fill: string, size: number): void {
  inkLayer('append', (ctx) => {
    ctx.fillStyle = fill
    ctx.beginPath()
    ctx.arc(p.x, p.y, size / 2, 0, Math.PI * 2)
    ctx.fill()
  })
}

function appendSegment(stroke: Stroke, index: number): void {
  const points = stroke.points
  inkLayer('append', (ctx) => {
    ctx.strokeStyle = stroke.color
    ctx.lineWidth = stroke.size
    ctx.lineCap = 'round'
    ctx.lineJoin = 'round'
    ctx.beginPath()
    if (index === 0) {
      const a = points[0]!
      const b = points[1]!
      ctx.moveTo(a.x, a.y)
      ctx.lineTo(b.x, b.y)
    } else {
      const prev = points[index - 1]!
      const p = points[index]!
      const next = points[index + 1]!
      // Quadratic through midpoints matches the settled stroke's shape.
      ctx.moveTo((prev.x + p.x) / 2, (prev.y + p.y) / 2)
      ctx.quadraticCurveTo(p.x, p.y, (p.x + next.x) / 2, (p.y + next.y) / 2)
    }
    ctx.stroke()
  })
}

/** Repaints the whole ink layer, for undo and clear. */
function repaintInk(): void {
  inkLayer('replace', (ctx) => {
    for (const stroke of strokes.value) drawStroke(ctx, stroke)
  })
}

function drawStroke(ctx: CanvasContext2D, stroke: Stroke): void {
  ctx.strokeStyle = stroke.color
  ctx.fillStyle = stroke.color
  ctx.lineWidth = stroke.size
  ctx.lineCap = 'round'
  ctx.lineJoin = 'round'
  const first = stroke.points[0]!
  if (stroke.points.length === 1) {
    ctx.beginPath()
    ctx.arc(first.x, first.y, stroke.size / 2, 0, Math.PI * 2)
    ctx.fill()
    return
  }
  ctx.beginPath()
  ctx.moveTo(first.x, first.y)
  if (stroke.points.length === 2) {
    const p = stroke.points[1]!
    ctx.lineTo(p.x, p.y)
  } else {
    // Quadratic curves through segment midpoints hide the faceting of
    // coalesced pointer samples.
    for (let i = 1; i < stroke.points.length - 1; i++) {
      const p = stroke.points[i]!
      const next = stroke.points[i + 1]!
      ctx.quadraticCurveTo(p.x, p.y, (p.x + next.x) / 2, (p.y + next.y) / 2)
    }
    const last = stroke.points[stroke.points.length - 1]!
    ctx.lineTo(last.x, last.y)
  }
  ctx.stroke()
}

function paintBackground(ctx: CanvasContext2D): void {
  ctx.fillStyle = '#FFFFFF'
  ctx.fillRect(0, 0, boardW, boardH)
  if (grid.value) {
    ctx.strokeStyle = '#EEF0F3'
    ctx.lineWidth = 1
    ctx.beginPath()
    for (let x = 24; x < boardW; x += 24) {
      ctx.moveTo(x, 0)
      ctx.lineTo(x, boardH)
    }
    for (let y = 24; y < boardH; y += 24) {
      ctx.moveTo(0, y)
      ctx.lineTo(boardW, y)
    }
    ctx.stroke()
  }
}


</script>

<style>
.page {
  width: 100%;
  height: 100%;
  padding: 20px;
  background-color: #f3f4f6;
  flex-direction: column;
  gap: 12px;
}

.head {
  flex-direction: row;
  align-items: center;
  gap: 12px;
}

.title {
  color: #111827;
  font-size: 22px;
  font-weight: 600;
}

.hint {
  color: #9ca3af;
  font-size: 12px;
}

.toolbar {
  flex-direction: row;
  align-items: center;
  gap: 10px;
}

.swatch {
  width: 24px;
  height: 24px;
  border-radius: 12px;
  border-width: 2px;
  flex-shrink: 0;
}

.divider {
  width: 1px;
  height: 22px;
  background-color: #d1d5db;
}

.label {
  color: #6b7280;
  font-size: 12px;
}

.slider {
  width: 140px;
}

.undo {
  padding: 6px;
  border-radius: 8px;
  background-color: #e5e7eb;
  color: #374151;
  font-size: 12px;
}

.spacer {
  flex-grow: 1;
}

.board {
  box-shadow: 0 1px 4px #00000014;
  flex-shrink: 0;
}

.overlay {
  position: absolute;
  top: 0;
  left: 0;
}

.status {
  flex-direction: row;
  align-items: center;
}
</style>