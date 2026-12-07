<template>
  <Text class="demo-title">Toast</Text>
  <View class="btn-row">
    <Button class="btn" @click="notify('已保存到 iCloud', 'success')">成功</Button>
    <Button class="btn btn-danger" @click="notify('网络不可用', 'error')">错误</Button>
    <Button class="btn" @click="notify('新版本可用', 'info')">信息</Button>
  </View>
  <Text class="hint">顶部堆叠 · 滑入淡出 · 点击或超时消失</Text>
</template>

<script setup lang="ts">
import { showToast, type ToastKind } from '@vuedraw/components'

const notify = (message: string, kind: ToastKind) => showToast(message, { kind })
</script>
