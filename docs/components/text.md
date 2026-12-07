# Text

Font size, weight, color, and CJK/Latin mix.

Source: [`web/demos/components/TextDemo.vue`](https://github.com/r1cardohj/vuedraw/blob/feat/wasm-spike/web/demos/components/TextDemo.vue)

<WasmDemo name="text" :height="210" title="Text live demo" />

## Usage

```vue
<Text :style="{ fontSize: 22, fontWeight: 600 }">大号标题</Text>
<Text :style="{ fontSize: 14 }">正文，支持中文与 English 混排</Text>
```
