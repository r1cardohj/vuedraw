<template>
  <Text class="demo-title">CheckBox</Text>
  <View v-for="item in items" :key="item.label" class="btn-row">
    <CheckBox v-model:checked="item.done" />
    <Text :style="{ fontSize: 14, color: '#374151' }">{{ item.label }}</Text>
  </View>
  <Text class="hint">已完成 {{ items.filter((item) => item.done).length }} / {{ items.length }}</Text>
</template>

<script setup lang="ts">
import { ref } from '@vuedraw/core'

const items = ref([
  { label: '写文档', done: true },
  { label: '跑测试', done: false },
  { label: '发版本', done: false },
])
</script>
