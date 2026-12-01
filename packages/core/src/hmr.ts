import type { Component, RenderFunction } from '@vue/runtime-core'
import type { VuedrawApp } from './renderer'

interface VueHmrRuntime {
  createRecord(id: string, component: Component): void
  rerender(id: string, render?: RenderFunction): void
  reload(id: string, component: Component): void
}

interface VuedrawHmrRuntime {
  register(id: string, component: Component, changed: boolean, rerenderOnly?: boolean): void
  start(factory: () => VuedrawApp): void
}

declare global {
  var __VUE_HMR_RUNTIME__: VueHmrRuntime | undefined
  var __vuedrawHmr: VuedrawHmrRuntime | undefined
}

export function bootstrapApp(factory: () => VuedrawApp): void {
  const hmr = globalThis.__vuedrawHmr
  if (hmr) hmr.start(factory)
  else factory().mount()
}

export function installHmrRuntime(): void {
  if (globalThis.__vuedrawHmr) return

  let application: VuedrawApp | null = null

  globalThis.__vuedrawHmr = {
    register(id, component, changed, rerenderOnly = false) {
      const runtime = globalThis.__VUE_HMR_RUNTIME__
      if (!runtime) throw new Error('Vue HMR runtime is unavailable')

      const definition = component as Component & { __hmrId: string; render?: RenderFunction }
      definition.__hmrId = id
      runtime.createRecord(id, definition)
      if (!changed || !application) return
      if (rerenderOnly) runtime.rerender(id, definition.render)
      else runtime.reload(id, definition)
    },
    start(factory) {
      if (application) return
      application = factory()
      application.mount()
    },
  }
}
