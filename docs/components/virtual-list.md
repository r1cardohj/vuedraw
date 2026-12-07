# VirtualList

Fixed-height virtualization (1000 rows in the demo).

Source: [`web/demos/components/VirtualListDemo.vue`](https://github.com/r1cardohj/vuedraw/blob/feat/wasm-spike/web/demos/components/VirtualListDemo.vue)

<WasmDemo name="virtuallist" :height="330" title="VirtualList live demo" />

## Usage

```vue
<VirtualList :items="items" :item-height="36">
  <template #default="{ item }">…</template>
</VirtualList>
```
