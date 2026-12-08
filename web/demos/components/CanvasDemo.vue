<template>
  <Text class="demo-title">Canvas</Text>
  <View class="btn-row">
    <Canvas :width="320" :height="200" :draw="drawShapes" />
  </View>
  <View class="btn-row">
    <Button class="btn" @click="seed += 1">换配色</Button>
  </View>
  <Text class="hint">path stroke / fill · round cap · evenodd · gradient</Text>
</template>

<script setup lang="ts">
import { ref } from '@vuedraw/core'
import type { CanvasContext2D } from '@vuedraw/components'

const seed = ref(0)

const palettes = [
  ['#0A84FF', '#34C759', '#FF9F0A', '#FFFFFF'],
  ['#FF375F', '#BF5AF2', '#64D2FF', '#FFFFFF'],
  ['#30D158', '#FFD60A', '#FF453A', '#FFFFFF'],
]

function drawShapes(ctx: CanvasContext2D): void {
  const palette = palettes[seed.value % palettes.length]!
  const a = palette[0]!
  const b = palette[1]!
  const c = palette[2]!
  const ink = palette[3]!
  const w = 320
  const h = 200

  const wash = ctx.createLinearGradient(0, 0, w, h)
  ctx.addColorStop(wash, 0, '#0F172A')
  ctx.addColorStop(wash, 1, '#1E293B')
  ctx.fillStyle = wash
  ctx.fillRect(0, 0, w, h)

  ctx.beginPath()
  ctx.arc(78, 100, 48, 0, Math.PI * 2)
  ctx.moveTo(102, 100)
  ctx.arc(78, 100, 24, 0, Math.PI * 2)
  ctx.fillStyle = a
  ctx.fill('evenodd')

  ctx.beginPath()
  for (let i = 0; i < 10; i++) {
    const angle = -Math.PI / 2 + (i * Math.PI) / 5
    const radius = i % 2 === 0 ? 46 : 20
    const x = 188 + radius * Math.cos(angle)
    const y = 100 + radius * Math.sin(angle)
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

  ctx.strokeStyle = ink
  ctx.lineWidth = 5
  ctx.lineCap = 'round'
  ctx.lineJoin = 'round'
  ctx.beginPath()
  ctx.moveTo(248, 112)
  ctx.lineTo(262, 126)
  ctx.lineTo(292, 88)
  ctx.stroke()

  ctx.fillStyle = '#94A3B8'
  ctx.fontSize = 12
  ctx.fillText('Canvas2D → host / wasm presenter', 12, 22)
}
</script>
