import { VuedrawComponents } from '@vuedraw/components'
import { bootstrapApp, createApp } from '@vuedraw/core'
import { createDesktopHost } from '@vuedraw/renderer-desktop'
import App from './App.vue'

bootstrapApp(() => {
  const app = createApp(App, createDesktopHost())
  app.use(VuedrawComponents)
  return app
})
