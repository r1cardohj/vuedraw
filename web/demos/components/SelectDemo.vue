<template>
  <Text class="demo-title">Select</Text>
  <Select v-model="fruit" :options="options" :width="220" />
  <Text class="hint">选中 {{ fruit }} · 菜单对齐选中项</Text>
</template>

<script setup lang="ts">
import { ref } from '@vuedraw/core'
import type { SelectOption } from '@vuedraw/components'

const fruit = ref('apple')
const options: SelectOption[] = [
  { label: '苹果', value: 'apple' },
  { label: '香蕉', value: 'banana' },
  { label: '樱桃', value: 'cherry' },
  { separator: true },
  { label: '榴莲（缺货）', value: 'durian', disabled: true },
]
</script>
