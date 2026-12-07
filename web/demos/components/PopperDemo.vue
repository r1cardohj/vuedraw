<template>
  <Text class="demo-title">Popper + MenuItem</Text>
  <View class="popper-trigger" @layout="layout" @click="open = !open">
    <Text :style="{ fontSize: 13, color: '#111827' }">更多 ▾</Text>
  </View>
  <Popper v-model:open="open" :anchor="rect" :anchor-id="anchorId" placement="bottom-start" :panel-style="panelStyle">
    <MenuItem label="重命名" @select="pick('重命名')" />
    <MenuItem label="复制" @select="pick('复制')" />
    <MenuItem label="删除" @select="pick('删除')" />
  </Popper>
  <Text class="hint">{{ picked ? `选择了「${picked}」` : '通用锚点定位 · 点外部关闭' }}</Text>
</template>

<script setup lang="ts">
import { ref } from '@vuedraw/core'
import { useAnchor, type Style } from '@vuedraw/components'

const open = ref(false)
const { rect, anchorId, update: layout } = useAnchor(() => open.value)
const picked = ref('')
const panelStyle: Style = {
  alignItems: 'stretch',
  backgroundColor: '#FFFFFFFA',
  borderRadius: 16,
  borderWidth: 1,
  borderColor: '#FFFFFF80',
  boxShadow: '0 10px 30px #00000029, 0 2px 8px #00000014',
  paddingTop: 5,
  paddingBottom: 5,
  paddingLeft: 5,
  paddingRight: 5,
  minWidth: 140,
}
const pick = (action: string) => {
  picked.value = action
  open.value = false
}
</script>

<style>
.popper-trigger {
  flex-direction: row;
  align-items: center;
  gap: 6px;
  height: 28px;
  width: 96px;
  border-radius: 14px;
  background-color: #78788024;
  padding-left: 10px;
  padding-right: 6px;
}
</style>
