# Popper

Anchor positioning plus MenuItem.

Source: [`web/demos/components/PopperDemo.vue`](https://github.com/r1cardohj/vuedraw/blob/feat/wasm-spike/web/demos/components/PopperDemo.vue)

<WasmDemo name="popper" :height="260" title="Popper live demo" />

## Usage

```vue
<Popper v-model:open="open" :anchor="rect" placement="bottom-start">
  <MenuItem label="重命名" @select="…" />
</Popper>
```
