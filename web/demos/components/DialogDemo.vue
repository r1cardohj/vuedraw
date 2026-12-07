<template>
  <Text class="demo-title">Dialog</Text>
  <Button class="btn" @click="open = true">打开对话框</Button>
  <Text class="hint">遮罩淡入 · 卡片弹簧缩放 · 点遮罩/取消关闭</Text>
  <Dialog
    v-model="open"
    title="删除项目？"
    message="此操作不可撤销，项目将从所有设备移除。"
    confirm-text="删除"
    cancel-text="取消"
  />
</template>

<script setup lang="ts">
import { ref } from '@vuedraw/core'

const open = ref(false)
</script>
