# VirtualList

Row windowing for long lists. Default is fixed `item-height`; set `variable-height` to measure rows and window with estimated heights (used by Markdown preview blocks).

Source: [`web/demos/components/VirtualListDemo.vue`](https://github.com/r1cardohj/vuedraw/blob/feat/wasm-spike/web/demos/components/VirtualListDemo.vue)

<WasmDemo name="virtuallist" :height="330" title="VirtualList live demo" />

## Usage

```vue
<VirtualList :items="items" :item-height="36">
  <template #default="{ item }">…</template>
</VirtualList>

<VirtualList
  :items="blocks"
  :item-height="36"
  variable-height
  :item-gap="12"
  :overscan="4"
>
  <template #default="{ item }">…</template>
</VirtualList>
```
