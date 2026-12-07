<template>
  <View class="container">
    <View class="toolbar">
      <Button class="tool" @click="openMarkdown">Open</Button>
      <Button class="tool" @click="saveMarkdown">Save</Button>
      <Text class="path">{{ pathLabel }}</Text>
    </View>
    <View class="panes">
      <ScrollView class="pane editor-pane">
        <TextArea v-model="draft" class="editor" placeholder="Write markdown…" />
      </ScrollView>
      <ScrollView class="pane preview">
        <Markdown :source="draft" />
      </ScrollView>
    </View>
  </View>
</template>

<script setup lang="ts">
import { computed, ref } from '@vuedraw/core'
import { openFile, saveFile } from '@vuedraw/native'

const draft = ref('# Hello Markdown\n\nType on the left, see the preview on the right.\n\nSome **bold**, *italic*, and `inline code` in one paragraph.\n\n- [x] Go parser\n- [ ] TextArea\n\n```go\nfmt.Println("hi")\n```\n\n| Strategy | Per token |\n|:--|--:|\n| Re-parse all | O(n) |\n| **MyGo** | O(open block) |\n\n[Read the guide](https://example.com/guide), or [mail us](mailto:hi@example.com).\n\n![Go gopher](https://go.dev/doc/gopher/frontpage.png)\n')
const chosenPath = ref('')

const pathLabel = computed(() => chosenPath.value || 'No file chosen')

const markdownFilters = [{ name: 'Markdown', extensions: ['md', 'markdown', 'txt'] }]

async function openMarkdown(): Promise<void> {
  const result = await openFile({
    title: 'Open Markdown',
    filters: markdownFilters,
  })
  if (result.canceled || !result.paths?.length) {
    chosenPath.value = '(open canceled)'
    return
  }
  chosenPath.value = result.paths.join(', ')
}

async function saveMarkdown(): Promise<void> {
  const defaultPath =
    chosenPath.value.includes('/') || chosenPath.value.includes('\\') ? chosenPath.value : 'note.md'
  const result = await saveFile({
    title: 'Save Markdown',
    defaultPath,
    filters: markdownFilters,
  })
  const path = result.paths?.[0]
  if (result.canceled || !path) {
    chosenPath.value = '(save canceled)'
    return
  }
  chosenPath.value = path
}
</script>

<style>
.container {
  height: 100%;
  padding: 16;
  gap: 12;
  background-color: #f9fafb;
}
.toolbar {
  flex-direction: row;
  align-items: center;
  gap: 8;
  flex-shrink: 0;
}
.tool {
  padding-top: 8;
  padding-right: 14;
  padding-bottom: 8;
  padding-left: 14;
  background-color: #2563eb;
  border-radius: 8;
  color: #ffffff;
  font-size: 14;
}
.path {
  color: #4b5563;
  font-size: 13;
  flex-grow: 1;
}
.panes {
  flex-direction: row;
  gap: 12;
  flex-grow: 1;
  width: 100%;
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
