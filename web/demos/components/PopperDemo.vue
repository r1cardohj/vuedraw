<template>
  <View class="popper-card">
    <Text class="demo-title">Popper（通用锚点定位）</Text>
    <View class="popper-trigger" @layout="layout" @click="open = !open">
      <Text class="popper-trigger-label">更多 ▾</Text>
    </View>
    <Popper v-model:open="open" :anchor="rect" :anchor-id="anchorId" placement="bottom-start" :panel-style="panelStyle">
      <MenuItem label="重命名" @select="pick('重命名')" />
      <MenuItem label="复制" @select="pick('复制')" />
      <View class="popper-sep" />
      <MenuItem label="删除" @select="pick('删除')" />
    </Popper>
    <Text class="hint">{{ picked ? `选择了「${picked}」` : '点外部或 Esc 关闭 · 事件穿透到下层' }}</Text>
  </View>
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
.popper-card {
  width: 100%;
  background-color: #ffffff;
  border-radius: 12px;
  padding: 16px;
  flex-direction: column;
  gap: 10px;
}

.demo-title {
  font-size: 16px;
}

.popper-trigger {
  flex-direction: row;
  align-items: center;
  height: 28px;
  padding-left: 10px;
  padding-right: 10px;
  background-color: #78788024;
  border-radius: 14px;
  border-width: 1px;
  border-color: #ffffff66;
}

.popper-trigger-label {
  color: #1d1d1f;
  font-size: 13px;
}

.popper-sep {
  height: 1px;
  margin-top: 4px;
  margin-bottom: 4px;
  background-color: #00000014;
}
</style>
