# Canvas

Vector drawing via a Canvas2D-style recorder. The desktop host rasterizes the recording; the js/wasm presenter replays the same flat ops in the browser.

Source: [`web/demos/components/CanvasDemo.vue`](https://github.com/r1cardohj/vuedraw/blob/master/web/demos/components/CanvasDemo.vue)

<WasmDemo name="canvas" :height="300" title="Canvas live demo" />

## Usage

```vue
<script setup>
import { Canvas, type CanvasContext2D } from '@vuedraw/components'

function draw(ctx: CanvasContext2D) {
  ctx.strokeStyle = '#ffffff'
  ctx.lineWidth = 3
  ctx.lineCap = 'round'
  ctx.beginPath()
  ctx.moveTo(20, 40)
  ctx.lineTo(35, 55)
  ctx.lineTo(60, 25)
  ctx.stroke()
}
</script>

<template>
  <Canvas :width="80" :height="80" :draw="draw" />
</template>
```
