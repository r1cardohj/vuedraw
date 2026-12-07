<template>
  <Text class="demo-title">VirtualList</Text>
  <VirtualList
    :items="items"
    :item-height="36"
    :style="{ height: 220, backgroundColor: '#ffffff', borderRadius: 8 }"
  >
    <template #default="{ item }">
      <Text :style="{ fontSize: 13, color: '#374151', padding: 8 }">{{ item }}</Text>
    </template>
  </VirtualList>
  <Text class="hint">1000 行 · 只渲染可见区间，滚动在 Go 侧</Text>
</template>

<script setup lang="ts">
const items = Array.from({ length: 1000 }, (_, i) => `Row ${i + 1}`)
</script>
