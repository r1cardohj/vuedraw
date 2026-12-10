# VirtualList

Row windowing for long lists. Default is fixed `item-height` and the list **owns** a `ScrollView`. Set `variable-height` to measure rows and window with estimated heights. Set `content-tall` for mygo-style `MadeWhileShown`: a plain `view` as high as its rows, windowed by the nearest scrolling ancestor's clip (Markdown preview).

Pass `:item-keys` (index-aligned keys) when the caller already keeps a stable key list; it avoids calling `item-key` once per row on every items change.

Source: [`web/demos/components/VirtualListDemo.vue`](https://github.com/r1cardohj/vuedraw/blob/feat/wasm-spike/web/demos/components/VirtualListDemo.vue)

<WasmDemo name="virtuallist" :height="330" title="VirtualList live demo" />

## Usage

```vue
<VirtualList :items="items" :item-height="36">
  <template #default="{ item }">…</template>
</VirtualList>

<!-- Own scroll (default) -->
<VirtualList
  :items="blocks"
  :item-height="36"
  variable-height
  :item-gap="12"
  :overscan="4"
>
  <template #default="{ item }">…</template>
</VirtualList>

<!-- Parent ScrollView scrolls; list is content-tall -->
<ScrollView>
  <VirtualList
    :items="blocks"
    :item-height="36"
    variable-height
    content-tall
    :item-gap="12"
  >
    <template #default="{ item }">…</template>
  </VirtualList>
</ScrollView>
```
