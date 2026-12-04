<template>
  <View class="container">
    <Text class="title">VueDraw Markdown</Text>
    <View class="panes">
      <ScrollView class="pane editor-pane">
        <TextArea v-model="draft" class="editor" placeholder="Write markdown…" />
      </ScrollView>
      <ScrollView class="pane preview">
        <MdBlock v-for="(block, index) in blocks" :key="index" :node="block" />
      </ScrollView>
    </View>
  </View>
</template>

<script setup lang="ts">
import { ref, watch } from '@vuedraw/core'
import { invoke } from '@vuedraw/native'
import { MdBlock, type MdNode } from './preview'

const draft = ref('# Hello Markdown\n\nType on the left, see the preview on the right.\n\nSome **bold**, *italic*, and `inline code` in one paragraph.\n\n- [x] Go parser\n- [ ] TextArea\n\n```go\nfmt.Println("hi")\n```\n')
const blocks = ref<MdNode[]>([])
let sequence = 0
let pending = false
let lastEdit = 0

function runParse(): void {
  const id = ++sequence
  invoke<MdNode>('markdown.parse', { source: draft.value }).then((root) => {
    if (id === sequence) blocks.value = root.children ?? []
  }).catch(() => {})
}

function tick(): void {
  if (Date.now() - lastEdit < 100) {
    requestAnimationFrame(tick)
    return
  }
  pending = false
  runParse()
}

watch(draft, () => {
  lastEdit = Date.now()
  if (pending) return
  pending = true
  try {
    requestAnimationFrame(tick)
  } catch {
    pending = false
    runParse()
  }
}, { immediate: true })
</script>

<style>
.container {
  height: 100%;
  padding: 16;
  gap: 12;
  background-color: #f9fafb;
}
.title {
  font-size: 20;
  font-weight: 700;
}
.panes {
  flex-direction: row;
  gap: 12;
  flex-grow: 1;
}
.pane {
  width: 50%;
  height: 100%;
  background-color: #ffffff;
  border-radius: 8;
  padding: 12;
}
.editor {
  width: 100%;
}
.preview {
  gap: 12;
}
</style>
