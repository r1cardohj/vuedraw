<template>
  <View class="container">
    <Text class="title">Counter Demo</Text>
    <Text class="platform">{{ platform }}</Text>
    <CounterValue :count="count" />
    <Button class="increment" @click="count += 1">+1</Button>
  </View>
</template>

<script setup lang="ts">
import { ref } from '@vuedraw/core'
import { getOperatingSystemInfo } from '@vuedraw/native'
import CounterValue from './CounterValue.vue'

const count = ref(0)
const platform = ref('Loading platform...')
getOperatingSystemInfo().then((info) => {
  platform.value = `${info.platform}/${info.architecture}`
})
</script>

<style>
.container {
  width: 100%;
  height: 100%;
  padding: 32px;
  background-color: #f3f4f6;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 20px;
}

.title {
  color: #111827;
  font-size: 28px;
  font-weight: 600;
}

.platform {
  color: #6b7280;
  font-size: 14px;
}

.count {
  color: #2563eb;
  font-size: 64px;
  font-weight: 600;
}

.increment {
  padding-top: 14px;
  padding-right: 28px;
  padding-bottom: 14px;
  padding-left: 28px;
  background-color: #2563eb;
  border-radius: 10px;
  color: #ffffff;
  font-size: 20px;
}
</style>
