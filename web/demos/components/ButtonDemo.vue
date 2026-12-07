<template>
  <Text class="demo-title">Button</Text>
  <View class="btn-row">
    <Button class="btn" @click="count += 1">主要按钮</Button>
    <Button class="btn btn-danger" @click="count += 1">危险按钮</Button>
    <Button class="btn" disabled>禁用</Button>
  </View>
  <Text class="hint">点击次数 {{ count }} · disabled 不响应点击</Text>
</template>

<script setup lang="ts">
import { ref } from '@vuedraw/core'

const count = ref(0)
</script>
