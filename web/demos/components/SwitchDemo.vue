<template>
  <Text class="demo-title">Switch</Text>
  <View class="btn-row">
    <Switch v-model="on" />
    <Text :style="{ fontSize: 14, color: '#374151' }">{{ on ? 'On' : 'Off' }}</Text>
  </View>
  <Text class="hint">Liquid Glass 风格 · 点击切换</Text>
</template>

<script setup lang="ts">
import { ref } from '@vuedraw/core'

const on = ref(false)
</script>
