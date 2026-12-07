<template>
  <Text class="demo-title">Slider</Text>
  <Slider v-model="value" :min="0" :max="100" />
  <Text class="hint">value = {{ Math.round(value) }} · 拖 knob 或点轨道</Text>
  <Slider v-model="ratio" :min="0" :max="1" />
  <Text class="hint">0..1 · {{ ratio.toFixed(2) }}</Text>
</template>

<script setup lang="ts">
import { ref } from '@vuedraw/core'

const value = ref(40)
const ratio = ref(0.5)
</script>
