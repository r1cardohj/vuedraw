<template>
  <Text class="demo-title">TransitionGroup</Text>
  <View class="btn-row">
    <Button class="btn" @click="add">添加</Button>
    <Button class="btn" @click="items = items.slice(0, -1)">删除</Button>
  </View>
  <VTransitionGroup :stagger="40" :duration="200" name="slide-up">
    <View
      v-for="item in items"
      :key="item"
      :style="{ backgroundColor: '#ffffff', borderRadius: 6, padding: 8, marginTop: 6 }"
    >
      <Text :style="{ fontSize: 13, color: '#374151' }">{{ item }}</Text>
    </View>
  </VTransitionGroup>
  <Text class="hint">增删走 enter/leave · 入场按索引错峰</Text>
</template>

<script setup lang="ts">
import { ref } from '@vuedraw/core'

const items = ref(['#1', '#2', '#3'])
let sequence = 3
const add = () => {
  items.value = [...items.value, `#${++sequence}`]
}
</script>
