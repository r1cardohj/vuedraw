import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { ref } from '@vue/reactivity'
import { afterEach, describe, expect, it } from 'vitest'
import { bootstrapApp, installHmrRuntime } from '../src/hmr'
import { createApp } from '../src/renderer'
import type { RenderFrame } from '@vuedraw/renderer-interface'
import { TestHost } from './helpers'

function renderedText(frame: RenderFrame | undefined): string[] {
  return frame?.commands.flatMap((command) => command.kind === 'text' ? [command.text] : []) ?? []
}

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

afterEach(() => {
  delete globalThis.__vuedrawHmr
})

describe('development HMR', () => {
  it('mounts the application only once across bundle evaluations', () => {
    installHmrRuntime()
    const host = new TestHost()
    let factories = 0

    const evaluateEntry = () => {
      bootstrapApp(() => {
        factories += 1
        return createApp({ render: () => h('text', 'mounted') }, host)
      })
    }

    evaluateEntry()
    evaluateEntry()

    expect(factories).toBe(1)
    expect(renderedText(host.frames.at(-1))).toEqual(['mounted'])
  })

  it('rerenders a template update without rerunning setup or resetting state', async () => {
    installHmrRuntime()
    const host = new TestHost()
    const count = ref(0)
    let setups = 0
    const id = `test-child-${Math.random()}`
    const makeChild = (label: string) => defineComponent({
      setup() {
        setups += 1
        return { count }
      },
      render() {
        return h('text', `${label}:${this.count}`)
      },
    })
    const initialChild = makeChild('before')
    globalThis.__vuedrawHmr?.register(id, initialChild, 'none')
    const root = defineComponent({ render: () => h('view', h(initialChild)) })

    bootstrapApp(() => createApp(root, host))
    count.value = 2
    await flushRender()
    expect(renderedText(host.frames.at(-1))).toEqual(['before:2'])

    globalThis.__vuedrawHmr?.register(id, makeChild('after'), 'rerender')
    await flushRender()

    expect(renderedText(host.frames.at(-1))).toEqual(['after:2'])
    expect(setups).toBe(1)
  })

  it('rerenders the root template while preserving state and event handlers', async () => {
    installHmrRuntime()
    const host = new TestHost()
    const id = `test-root-${Math.random()}`
    const makeRoot = (label: string) => defineComponent({
      setup() {
        const count = ref(0)
        return { count, increment: () => { count.value += 1 } }
      },
      render() {
        return h('view', [
          h('text', `${label}:${this.count}`),
          h('button', { onClick: this.increment }, '+1'),
        ])
      },
    })
    const initialRoot = makeRoot('before')
    globalThis.__vuedrawHmr?.register(id, initialRoot, 'none')
    bootstrapApp(() => createApp(initialRoot, host))

    let button = host.frames.at(-1)?.commands.find((command) => command.kind === 'text' && command.text === '+1')
    expect(button).toBeDefined()
    host.click((button?.x ?? 0) + 1, (button?.y ?? 0) + 1)
    await flushRender()
    expect(renderedText(host.frames.at(-1))).toEqual(['before:1', '+1'])

    globalThis.__vuedrawHmr?.register(id, makeRoot('after'), 'rerender')
    await flushRender()
    expect(renderedText(host.frames.at(-1))).toEqual(['after:1', '+1'])

    button = host.frames.at(-1)?.commands.find((command) => command.kind === 'text' && command.text === '+1')
    host.click((button?.x ?? 0) + 1, (button?.y ?? 0) + 1)
    await flushRender()
    expect(renderedText(host.frames.at(-1))).toEqual(['after:2', '+1'])
  })

  it('keeps the component untouched for a style-only update', async () => {
    installHmrRuntime()
    const host = new TestHost()
    let setups = 0
    const id = `test-style-${Math.random()}`
    const makeChild = (label: string) => defineComponent({
      setup() {
        setups += 1
      },
      render() {
        return h('text', label)
      },
    })
    const initialChild = makeChild('before')
    globalThis.__vuedrawHmr?.register(id, initialChild, 'none')
    const root = defineComponent({ render: () => h('view', h(initialChild)) })
    bootstrapApp(() => createApp(root, host))

    globalThis.__vuedrawHmr?.register(id, makeChild('after'), 'style')
    await flushRender()

    expect(renderedText(host.frames.at(-1))).toEqual(['before'])
    expect(setups).toBe(1)
  })

  it('remounts the root component in the same host after a script change', async () => {
    installHmrRuntime()
    const host = new TestHost()
    const id = `test-root-script-${Math.random()}`
    let setups = 0
    const makeRoot = (label: string) => defineComponent({
      setup() {
        setups += 1
        const count = ref(0)
        return { count }
      },
      render() {
        return h('text', `${label}:${this.count}`)
      },
    })
    const initialRoot = makeRoot('before')
    globalThis.__vuedrawHmr?.register(id, initialRoot, 'none')
    bootstrapApp(() => createApp(initialRoot, host))

    globalThis.__vuedrawHmr?.register(id, makeRoot('after'), 'reload')
    await flushRender()

    expect(renderedText(host.frames.at(-1))).toEqual(['after:0'])
    expect(setups).toBe(2)
  })

  it('reloads the component when its script changes', async () => {
    installHmrRuntime()
    const host = new TestHost()
    let setups = 0
    const id = `test-script-${Math.random()}`
    const makeChild = (label: string) => defineComponent({
      setup() {
        setups += 1
      },
      render() {
        return h('text', label)
      },
    })
    const initialChild = makeChild('before')
    globalThis.__vuedrawHmr?.register(id, initialChild, 'none')
    const root = defineComponent({ render: () => h('view', h(initialChild)) })
    bootstrapApp(() => createApp(root, host))

    globalThis.__vuedrawHmr?.register(id, makeChild('after'), 'reload')
    await flushRender()

    expect(renderedText(host.frames.at(-1))).toEqual(['after'])
    expect(setups).toBe(2)
  })
})
