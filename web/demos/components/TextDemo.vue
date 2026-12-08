<template>
  <Text class="demo-title">Text</Text>
  <Text :style="{ fontSize: 22, fontWeight: 600, color: '#111827' }">大号标题 22px / 600</Text>
  <Text :style="{ fontSize: 14, color: '#374151' }">正文 14px，支持中文与 English 混排</Text>
  <Text :style="{ fontSize: 12, color: '#6b7280' }">辅助说明 12px 灰色</Text>
  <Text :style="{ fontSize: 14, fontWeight: 700, color: '#2563eb' }">加粗着色文本</Text>
  <View selectable>
    <Text :style="{ fontSize: 14, color: '#374151' }">可选区第一段：从这里开始拖动。</Text>
    <Text :style="{ fontSize: 14, color: '#374151' }">可选区第二段：跨段落选择并复制。</Text>
  </View>
</template>
