# Text

Font size, weight, color, and CJK/Latin mix.

Source: [`web/demos/components/TextDemo.vue`](https://github.com/r1cardohj/vuedraw/blob/feat/wasm-spike/web/demos/components/TextDemo.vue)

<WasmDemo name="text" :height="270" title="Text live demo" />

## Usage

```vue
<Text :style="{ fontSize: 22, fontWeight: 600 }">大号标题</Text>
<Text :style="{ fontSize: 14 }">正文，支持中文与 English 混排</Text>
```

## Selection

Text is not selectable by default. Set `selectable` on one text element to enable mouse drag selection and copying with `Ctrl/Cmd+C`:

```vue
<Text selectable>Drag to select and copy this text.</Text>
```

Set it on a container to share one selection across its descendant text elements. Copying joins the selected paragraphs with newlines. A nested selectable container starts an independent scope, and `:selectable="false"` excludes a text or subtree from its parent scope:

```vue
<View selectable>
  <Text>First paragraph.</Text>
  <Text>Second paragraph.</Text>
  <Text :selectable="false">This label is excluded.</Text>
</View>
```

Buttons and text inputs keep their own pointer behavior. The Markdown component enables a container selection by default; pass `:selectable="false"` to disable it:

```vue
<Markdown :source="source" />
<Markdown :source="source" :selectable="false" />
```

Default preview tree matches master: a flat selectable `view` with `gap: 12` (parent `ScrollView` scrolls). Opt into variable-height windowing with `:windowing="true"` (engages from `:windowing-threshold`, default `64`). Tune parse lag with `:debounce-ms` (default `100`). Soft comfort for the split TextArea + preview path is still roughly under ~1k lines until incremental parse lands — prefer fixtures/benches over relying on the root README.
