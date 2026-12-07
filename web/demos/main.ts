import { defineComponent, h } from '@vue/runtime-core'
import { VuedrawComponents } from '@vuedraw/components'
import { bootstrapApp, createApp } from '@vuedraw/core'
import { createDesktopHost } from '@vuedraw/renderer-desktop'
import DemoShell from './DemoShell.vue'
import { demos } from './components'

const name = (globalThis as typeof globalThis & { __vuedrawDemo?: string }).__vuedrawDemo ?? 'button'
const demo = demos[name] ?? demos.button

const Root = defineComponent({
  setup: () => () => h(DemoShell, null, { default: () => h(demo) }),
})

bootstrapApp(() => {
  const app = createApp(Root, createDesktopHost())
  app.use(VuedrawComponents)
  return app
})
