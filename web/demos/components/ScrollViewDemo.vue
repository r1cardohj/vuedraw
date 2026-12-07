<template>
  <Text class="demo-title">ScrollView</Text>
  <View class="btn-row">
    <Button class="btn" @click="scrollY = 0">顶部</Button>
    <Button class="btn" @click="scrollY = 240">滚到 240</Button>
  </View>
  <ScrollView :scrollTop="scrollY" :style="{ height: 200, scrollBehavior: 'smooth', backgroundColor: '#ffffff', borderRadius: 8 }">
    <View v-for="i in 12" :key="i" :style="{ padding: 10, flexDirection: 'column' }">
      <Text :style="{ fontSize: 13, color: '#374151' }">第 {{ i }} 行 · 滚轮或拖动滚动条</Text>
    </View>
  </ScrollView>
  <Text class="hint">scrollTop 目标变化走原生缓动</Text>
</template>

<script setup lang="ts">
import { ref } from '@vuedraw/core'

const scrollY = ref(0)
</script>
