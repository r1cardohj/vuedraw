# Getting started

VueDraw apps are Vue SFCs rendered by a custom `@vue/runtime-core` host, executed in moejs, and painted by a native Windows/macOS backend (or the js/wasm Canvas2D presenter for docs demos).

## Requirements

- Node.js 22+
- Go 1.26+
- Windows with OpenGL 3.3, or macOS with Metal

## Scaffold and run Counter

Create a new application, install its dependencies, and start the desktop development process:

```bash
npx @vuedraw/cli new my-app
cd my-app
npm install
npm run dev
```

`npm run dev` builds the native host, starts Vite in watch mode, and opens the generated Counter window. Editing the Vue files reloads the running app.

![The generated my-app Counter window](/images/quickstart-counter.png)

The initial UI is defined in `src/App.vue`:

```vue
<template>
  <View class="container">
    <Text class="title">my-app</Text>
    <CounterValue :count="count" />
    <Button class="increment" @click="count += 1">+1</Button>
  </View>
</template>

<script setup lang="ts">
import { ref } from '@vuedraw/core'
import CounterValue from './CounterValue.vue'

const count = ref(0)
</script>

<style>
.container {
  width: 100%;
  height: 100%;
  padding: 32px;
  background-color: #f3f4f6;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 20px;
}
.title { color: #111827; font-size: 28px; font-weight: 600; }
.count { color: #2563eb; font-size: 64px; font-weight: 600; }
.increment {
  padding-top: 14px;
  padding-right: 28px;
  padding-bottom: 14px;
  padding-left: 28px;
  background-color: #2563eb;
  border-radius: 10px;
  color: #ffffff;
  font-size: 20px;
}
</style>
```

Or initialize into an existing directory without clobbering files:

```bash
npx @vuedraw/cli init [dir]
```

## Window config

Declare the initial native window in `vuedraw.config.json`:

```json
{
  "window": {
    "title": "Todo",
    "width": 800,
    "height": 600,
    "minWidth": 480,
    "minHeight": 360,
    "resizable": true
  },
  "native": {
    "features": ["fs", "http", "markdown"]
  }
}
```

Optional `native.features` gate `fs`, `http`, and `markdown`. `http` also allows `http(s)` image sources; local paths and data URLs need no flag. File dialogs, menus, tray, and multi-window are host builtins — they do not need a features flag.

## Run examples from this repo

```bash
npm install
npm run dev            # Counter
npm run dev:todo
npm run dev:windows    # multi-window Model A
```

## Docs site (this site)

```bash
npm run build:wasm     # builds vuedraw.wasm + demo bundles
npm run docs:dev       # VuePress at http://localhost:8080
```

Without WASM artifacts, pages still render; live canvases show a short prepare hint.

See the root `README.md` for build, smoke tests, and architecture notes.
