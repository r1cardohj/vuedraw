<template>
  <View class="container">
    <!--<Text class="title">VueDraw Markdown</Text>-->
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
import { ref } from '@vuedraw/core'

const draft = ref('# Hello Markdown\n\nType on the left, see the preview on the right.\n\nSome **bold**, *italic*, and `inline code` in one paragraph.\n\n- [x] Go parser\n- [ ] TextArea\n\n```go\nfmt.Println("hi")\n```\n\n| Strategy | Per token |\n|:--|--:|\n| Re-parse all | O(n) |\n| **MyGo** | O(open block) |\n\n[Read the guide](https://example.com/guide), or [mail us](mailto:hi@example.com).\n\n![Go gopher](https://go.dev/doc/gopher/frontpage.png)\n')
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
