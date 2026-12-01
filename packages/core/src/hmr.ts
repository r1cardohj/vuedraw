import type { Component, RenderFunction } from '@vue/runtime-core'
import type { VuedrawApp } from './renderer'
import { removeStyles } from './styles'

interface VueHmrRuntime {
  createRecord(id: string, component: Component): void
  rerender(id: string, render?: RenderFunction): void
  reload(id: string, component: Component): void
}

type HmrUpdate = 'none' | 'style' | 'rerender' | 'reload'

interface VuedrawHmrRuntime {
  begin(): void
  registerStyle(id: string): void
  register(id: string, component: Component, update: HmrUpdate): void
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
  const existing = globalThis.__vuedrawHmr
  if (existing) {
    existing.begin()
    return
  }

  let application: VuedrawApp | null = null
  let currentStyles = new Set<string>()
  let registeredStyles = new Set<string>()
  const commitStyles = () => {
    for (const id of registeredStyles) {
      if (!currentStyles.has(id)) removeStyles(id)
    }
    registeredStyles = currentStyles
    currentStyles = new Set()
  }

  globalThis.__vuedrawHmr = {
    begin() {
      currentStyles = new Set()
    },
    registerStyle(id) {
      currentStyles.add(id)
    },
    register(id, component, update) {
      const runtime = globalThis.__VUE_HMR_RUNTIME__
      if (!runtime) throw new Error('Vue HMR runtime is unavailable')

      const definition = component as Component & { __hmrId: string; render?: RenderFunction }
      definition.__hmrId = id
      runtime.createRecord(id, definition)
      if (update === 'none' || !application) return
      if (update === 'style') return
      if (update === 'rerender') runtime.rerender(id, definition.render)
      else runtime.reload(id, definition)
    },
    start(factory) {
      if (!application) {
        application = factory()
        application.mount()
      }
      commitStyles()
    },
  }
}
