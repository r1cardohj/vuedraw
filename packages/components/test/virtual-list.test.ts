import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createApp } from '@vuedraw/core'
import { TestHost } from '../../core/test/helpers'
import { VirtualList } from '../src/virtual-list'

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
  await nextTick()
}

function renderedItems(host: TestHost): string[] {
  return host.frames.at(-1)?.commands.flatMap((command) => command.kind === 'text' ? [command.text] : []) ?? []
}

afterEach(() => { vi.unstubAllGlobals() })

describe('VirtualList', () => {
  it('builds only visible rows and preserves the full scroll range', async () => {
    vi.stubGlobal('requestAnimationFrame', undefined)
    const host = new TestHost()
    const items = Array.from({ length: 1000 }, (_, index) => `Row ${index}`)
    const app = createApp(defineComponent({
      setup() {
        return () => h(VirtualList, {
          items,
          itemHeight: 30,
          style: { width: 200, height: 100 },
        }, {
          default: ({ item }: { item: string }) => h('text', item),
        })
      },
    }), host)
    app.mount()
    await flushRender()

    expect(host.frames.at(-1)?.boxes[0]).toMatchObject({ height: 100, maxScrollY: 29_900 })
    expect(renderedItems(host).length).toBeLessThan(10)
    expect(renderedItems(host)).toContain('Row 0')
    expect(renderedItems(host)).not.toContain('Row 999')

    host.wheel(3000, 10, 10)
    await flushRender()
    expect(renderedItems(host)).toContain('Row 100')
    expect(renderedItems(host)).not.toContain('Row 0')
    expect(renderedItems(host).length).toBeLessThan(10)
    app.unmount()
  })

  it('renders an empty slot without creating row content', async () => {
    const host = new TestHost()
    const app = createApp(defineComponent({
      setup() {
        return () => h(VirtualList, {
          items: [], itemHeight: 30, style: { width: 200, height: 100 },
        }, {
          default: () => h('text', 'Unused'),
          empty: () => h('text', 'Empty'),
        })
      },
    }), host)
    app.mount()
    await flushRender()
    expect(renderedItems(host)).toEqual(['Empty'])
    expect(host.frames.at(-1)?.boxes[0]?.maxScrollY).toBe(0)
    app.unmount()
  })
})
