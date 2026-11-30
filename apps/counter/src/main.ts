import { VuedrawComponents } from '@vuedraw/components'
import { createApp } from '@vuedraw/core'
import { createCanvasKitHost } from '@vuedraw/renderer-canvaskit'
import App from './App.vue'
import './style.css'

async function bootstrap(): Promise<void> {
  const canvas = document.querySelector('#app')
  if (!(canvas instanceof HTMLCanvasElement)) {
    throw new Error('Missing application canvas')
  }

  const host = await createCanvasKitHost(canvas)
  const app = createApp(App, host)
  app.use(VuedrawComponents)
  app.mount()
}

bootstrap().catch((error: unknown) => {
  console.error(error)
})
