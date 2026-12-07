<template>
  <Text class="demo-title">VTransition</Text>
  <Button class="btn" @click="show = !show">{{ show ? '离场' : '入场' }}</Button>
  <VTransition :show="show" name="slide-up" :duration="250">
    <View :style="{ backgroundColor: '#2563eb', borderRadius: 8, padding: 16, marginTop: 8 }">
      <Text :style="{ color: '#ffffff', fontSize: 13 }">离场动画结束后才卸载</Text>
    </View>
  </VTransition>
  <Text class="hint">离场中途再点入场可平滑掉头</Text>
</template>

<script setup lang="ts">
import { ref } from '@vuedraw/core'

const show = ref(false)
</script>
