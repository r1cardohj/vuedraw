# Button

Click and disabled states.

Source: [`web/demos/components/ButtonDemo.vue`](https://github.com/r1cardohj/vuedraw/blob/feat/wasm-spike/web/demos/components/ButtonDemo.vue)

<WasmDemo name="button" :height="130" title="Button live demo" />

## Usage

```vue
<template>
  <Button class="btn" @click="count += 1">主要按钮</Button>
  <Button class="btn" disabled>禁用</Button>
</template>
```
