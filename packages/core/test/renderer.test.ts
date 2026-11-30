import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { ref } from '@vue/reactivity'
import { describe, expect, it } from 'vitest'
import { createApp } from '../src/renderer'
import type { RenderFrame } from '@vuedraw/renderer-interface'
import { TestHost } from './helpers'

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

function renderedText(frame: RenderFrame | undefined): string[] {
  return frame?.commands.flatMap((command) => command.kind === 'text' ? [command.text] : []) ?? []
}

describe('createApp', () => {
  it('rerenders reactive text, conditional nodes, and lists', async () => {
    const host = new TestHost()
    const count = ref(0)
    const visible = ref(true)
    const items = ref(['A'])
    const component = defineComponent({
      setup() {
        return () => h('view', [
          visible.value ? h('text', String(count.value)) : null,
          ...items.value.map((item) => h('text', { key: item }, item)),
        ])
      },
    })
    const app = createApp(component, host)

    app.mount()
    expect(renderedText(host.frames.at(-1))).toEqual(['0', 'A'])

    count.value = 1
    await flushRender()
    expect(renderedText(host.frames.at(-1))).toEqual(['1', 'A'])

    visible.value = false
    items.value = ['B', 'C']
    await flushRender()
    expect(renderedText(host.frames.at(-1))).toEqual(['B', 'C'])

    const frameCount = host.frames.length
    app.unmount()
    items.value = ['D']
    await flushRender()
    expect(host.frames).toHaveLength(frameCount)
  })

  it('connects native clicks to component handlers and redraws after resizing', async () => {
    const host = new TestHost()
    const count = ref(0)
    const component = defineComponent({
      setup() {
        return () => h('view', {
          style: { width: 200, height: 100 },
        }, [
          h('button', {
            style: { width: 100, height: 40 },
            onClick: () => { count.value += 1 },
          }, String(count.value)),
        ])
      },
    })
    const app = createApp(component, host)
    app.mount()

    host.click(10, 10)
    await flushRender()
    expect(renderedText(host.frames.at(-1))).toEqual(['1'])

    host.resizeTo(640, 480)
    await flushRender()
    expect(host.frames.at(-1)?.viewport).toEqual({ width: 640, height: 480 })

    app.unmount()
  })
})
