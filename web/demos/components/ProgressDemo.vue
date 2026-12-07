<template>
  <Text class="demo-title">Progress</Text>
  <Progress :value="value" />
  <View class="btn-row">
    <Button class="btn" @click="value = Math.min(1, value + 0.25)">+25%</Button>
    <Button class="btn" @click="indeterminate = !indeterminate">{{ indeterminate ? '确定' : '不确定' }}</Button>
  </View>
  <Progress :indeterminate="indeterminate" />
  <Text class="hint">当前 {{ Math.round(value * 100) }}%</Text>
</template>

<script setup lang="ts">
import { ref } from '@vuedraw/core'

const value = ref(0.3)
const indeterminate = ref(false)
</script>
