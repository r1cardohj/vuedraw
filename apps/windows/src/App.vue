<template>
  <View class="container">
    <Text class="title">{{ isPrimary ? 'VueDraw Windows' : 'Secondary Window' }}</Text>
    <Text class="subtitle">Window: {{ windowId }}</Text>
    <View class="counter-row">
      <Text class="counter-label">{{ isPrimary ? 'Primary' : 'Secondary' }} clicks: {{ clicks }}</Text>
      <Button class="bump" @click="clicks += 1">+1</Button>
    </View>
    <Button v-if="isPrimary" class="action" @click="openSecondary">Open Window</Button>
    <template v-if="isPrimary">
      <Text class="status">Open windows: {{ windows.length }}</Text>
      <View v-for="id in windows" :key="id" class="window-row">
        <Text class="window-id">{{ id }}</Text>
        <Button class="row-button" @click="focusSecondary(id)">Focus</Button>
        <Button class="row-button close" @click="closeSecondary(id)">Close</Button>
      </View>
    </template>
    <template v-else>
      <Button class="action" @click="focusPrimary">Focus Primary</Button>
      <Button class="action close" @click="closeSelf">Close Window</Button>
    </template>
  </View>
</template>

<script setup lang="ts">
import { ref } from '@vuedraw/core'
import { closeWindow, onWindowClose, openWindow, showWindow } from '@vuedraw/native'

const windowId =
  (globalThis as typeof globalThis & { __vuedrawWindowId?: string }).__vuedrawWindowId ?? 'primary'
const isPrimary = windowId === 'primary'

const clicks = ref(0)
const windows = ref<string[]>([])
let nextTitle = 1

onWindowClose((id) => {
  windows.value = windows.value.filter((openId) => openId !== id)
})

async function openSecondary(): Promise<void> {
  const title = `Secondary ${nextTitle}`
  nextTitle += 1
  const { id } = await openWindow({ title, width: 480, height: 360 })
  windows.value.push(id)
}

async function focusSecondary(id: string): Promise<void> {
  await showWindow(id)
}

async function closeSecondary(id: string): Promise<void> {
  await closeWindow(id)
}

async function focusPrimary(): Promise<void> {
  await showWindow()
}

async function closeSelf(): Promise<void> {
  await closeWindow()
}
</script>

<style>
.container {
  width: 100%;
  height: 100%;
  padding: 24px;
  background-color: #f3f4f6;
  flex-direction: column;
  gap: 16px;
}

.title {
  height: 36px;
  flex-shrink: 0;
  color: #111827;
  font-size: 24px;
  font-weight: 600;
}

.subtitle {
  height: 24px;
  flex-shrink: 0;
  color: #6b7280;
  font-size: 14px;
}

.counter-row {
  height: 40px;
  flex-shrink: 0;
  flex-direction: row;
  align-items: center;
  gap: 12px;
}

.counter-label {
  width: 220px;
  color: #111827;
  font-size: 16px;
}

.bump {
  width: 72px;
  height: 36px;
  background-color: #2563eb;
  flex-shrink: 0;
}

.action {
  width: 180px;
  height: 40px;
  background-color: #2563eb;
  flex-shrink: 0;
}

.status {
  height: 24px;
  flex-shrink: 0;
  color: #6b7280;
  font-size: 14px;
}

.window-row {
  height: 44px;
  flex-shrink: 0;
  flex-direction: row;
  align-items: center;
  gap: 8px;
}

.window-id {
  width: 140px;
  color: #111827;
  font-size: 14px;
}

.row-button {
  width: 80px;
  height: 36px;
  flex-shrink: 0;
}

.close {
  background-color: #dc2626;
}
</style>
