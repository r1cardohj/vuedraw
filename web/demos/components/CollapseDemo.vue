<template>
  <Text class="demo-title">Collapse</Text>
  <Button class="btn" @click="collapsed = !collapsed">{{ collapsed ? '展开' : '收起' }}</Button>
  <Collapse :open="!collapsed" :duration="250">
    <View :style="{ flexDirection: 'column', gap: 6, paddingTop: 8 }">
      <Text :style="{ fontSize: 13, color: '#374151' }">内容常驻挂载，状态不丢</Text>
      <Text :style="{ fontSize: 13, color: '#374151' }">高度 0 ↔ 测量值，裁剪揭示</Text>
      <Text :style="{ fontSize: 13, color: '#374151' }">Go 侧每帧插值，不经过 Vue</Text>
    </View>
  </Collapse>
</template>

<script setup lang="ts">
import { ref } from '@vuedraw/core'

const collapsed = ref(true)
</script>
