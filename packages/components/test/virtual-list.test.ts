import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { describe, expect, it } from 'vitest'
import { createApp } from '@vuedraw/core'
import { nativeText, TestHost } from '../../core/test/helpers'
import { VirtualList, rowOffsets, visibleRowRange, windowFromLayout } from '../src/virtual-list'

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
  await nextTick()
}

function renderedItems(host: TestHost): string[] {
  return nativeText(host.frames.at(-1))
}

describe('VirtualList', () => {
  it('builds only visible rows after receiving native layout ranges', async () => {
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
    const list = host.frames.at(-1)?.roots[0]
    expect(list).toBeDefined()
    host.layout(list!.id, { x: 0, y: 0, width: 200, height: 100, scrollTop: 0, maxScrollY: 29_900 })
    await flushRender()

    expect(renderedItems(host).length).toBeLessThan(10)
    expect(renderedItems(host)).toContain('Row 0')
    expect(renderedItems(host)).not.toContain('Row 999')

    host.layout(list!.id, { x: 0, y: 0, width: 200, height: 100, scrollTop: 3000, maxScrollY: 29_900 })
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
    app.unmount()
  })

  it('windows variable-height rows from estimated offsets', async () => {
    const host = new TestHost()
    const items = Array.from({ length: 200 }, (_, index) => `Row ${index}`)
    const app = createApp(defineComponent({
      setup() {
        return () => h(VirtualList, {
          items,
          itemHeight: 40,
          itemGap: 8,
          variableHeight: true,
          overscan: 1,
          style: { width: 200, height: 100 },
        }, {
          default: ({ item }: { item: string }) => h('text', item),
        })
      },
    }), host)
    app.mount()
    const list = host.frames.at(-1)?.roots[0]
    expect(list).toBeDefined()
    host.layout(list!.id, { x: 0, y: 0, width: 200, height: 100, scrollTop: 0, maxScrollY: 9_000 })
    await flushRender()
    expect(renderedItems(host)).toContain('Row 0')
    expect(renderedItems(host)).not.toContain('Row 199')
    expect(renderedItems(host).length).toBeLessThan(12)

    host.layout(list!.id, { x: 0, y: 0, width: 200, height: 100, scrollTop: 2_400, maxScrollY: 9_000 })
    await flushRender()
    expect(renderedItems(host)).toContain('Row 50')
    expect(renderedItems(host)).not.toContain('Row 0')
    app.unmount()
  })

  it('does not rebuild rows on scrollTop changes that keep the same window', async () => {
    const host = new TestHost()
    const items = Array.from({ length: 100 }, (_, index) => `Row ${index}`)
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
    const list = host.frames.at(-1)?.roots[0]
    host.layout(list!.id, { x: 0, y: 0, width: 200, height: 100, scrollTop: 0, maxScrollY: 2_900 })
    await flushRender()
    const framesBefore = host.frames.length
    // Same visible window as scrollTop 0 with itemHeight 30 (start still 0).
    host.layout(list!.id, { x: 0, y: 0, width: 200, height: 100, scrollTop: 10, maxScrollY: 2_900 })
    await flushRender()
    expect(host.frames.length).toBe(framesBefore)
    app.unmount()
  })

  it('uses precomputed itemKeys instead of calling itemKey for every row', async () => {
    const host = new TestHost()
    const items = Array.from({ length: 200 }, (_, index) => `Row ${index}`)
    const app = createApp(defineComponent({
      setup() {
        return () => h(VirtualList, {
          items,
          itemKeys: items,
          itemKey: () => { throw new Error('itemKey called despite itemKeys') },
          itemHeight: 40,
          itemGap: 8,
          variableHeight: true,
          contentTall: true,
          overscan: 1,
          style: { width: 200 },
        }, {
          default: ({ item }: { item: string }) => h('text', item),
        })
      },
    }), host)
    app.mount()
    const list = host.frames.at(-1)?.roots[0]
    expect(list).toBeDefined()
    host.layout(list!.id, {
      x: 0, y: 0, width: 200, height: 8_800, scrollTop: 0, maxScrollY: 0,
      clipTop: 0, clipHeight: 100,
    })
    await flushRender()
    expect(renderedItems(host)).toContain('Row 0')
    expect(renderedItems(host)).not.toContain('Row 199')

    host.layout(list!.id, {
      x: 0, y: -2_400, width: 200, height: 8_800, scrollTop: 0, maxScrollY: 0,
      clipTop: 0, clipHeight: 100,
    })
    await flushRender()
    expect(renderedItems(host)).toContain('Row 50')
    app.unmount()
  })

  it('windows content-tall lists from ancestor clip (no owned ScrollView)', async () => {
    const host = new TestHost()
    const items = Array.from({ length: 200 }, (_, index) => `Row ${index}`)
    const app = createApp(defineComponent({
      setup() {
        return () => h(VirtualList, {
          items,
          itemHeight: 40,
          itemGap: 8,
          variableHeight: true,
          contentTall: true,
          overscan: 1,
          style: { width: 200 },
        }, {
          default: ({ item }: { item: string }) => h('text', item),
        })
      },
    }), host)
    app.mount()
    const list = host.frames.at(-1)?.roots[0]
    expect(list?.type).toBe('view')
    host.layout(list!.id, {
      x: 0, y: 0, width: 200, height: 9_600, scrollTop: 0, maxScrollY: 0,
      clipTop: 0, clipHeight: 100,
    })
    await flushRender()
    expect(renderedItems(host)).toContain('Row 0')
    expect(renderedItems(host)).not.toContain('Row 199')
    expect(renderedItems(host).length).toBeLessThan(12)

    host.layout(list!.id, {
      x: 0, y: -2_400, width: 200, height: 9_600, scrollTop: 0, maxScrollY: 0,
      clipTop: 0, clipHeight: 100,
    })
    await flushRender()
    expect(renderedItems(host)).toContain('Row 50')
    expect(renderedItems(host)).not.toContain('Row 0')
    app.unmount()
  })
})

describe('variable-height range math', () => {
  it('builds prefix offsets with gaps and finds the visible window', () => {
    const offsets = rowOffsets([10, 20, 30], 5)
    expect(offsets).toEqual([0, 15, 40, 70])
    expect(visibleRowRange(offsets, 0, 25, 0)).toEqual({ start: 0, end: 2 })
    expect(visibleRowRange(offsets, 16, 20, 1)).toEqual({ start: 0, end: 3 })
  })

  it('derives content-tall scroll from clip vs y', () => {
    expect(windowFromLayout({
      x: 0, y: -400, width: 200, height: 5000, scrollTop: 0, maxScrollY: 0,
      clipTop: 0, clipHeight: 120,
    }, true)).toEqual({ scrollTop: 400, viewportHeight: 120 })
    expect(windowFromLayout({
      x: 0, y: 0, width: 200, height: 100, scrollTop: 90, maxScrollY: 900,
    }, false)).toEqual({ scrollTop: 90, viewportHeight: 100 })
  })
})
