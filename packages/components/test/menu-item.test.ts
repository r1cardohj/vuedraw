import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { describe, expect, it } from 'vitest'
import { createApp } from '@vuedraw/core'
import { TestHost } from '../../core/test/helpers'
import { MenuItem } from '../src/menu-item'

async function flush(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

function mountItem(props: Record<string, unknown> = {}) {
  const host = new TestHost()
  let selected = 0
  const app = createApp(defineComponent({
    setup() {
      return () => h(MenuItem, { label: 'Rename', ...props, onSelect: () => { selected += 1 } })
    },
  }), host)
  app.mount()
  const item = host.frames.at(-1)!.roots[0]!
  host.layout(item.id, { x: 10, y: 10, width: 180, height: 30, scrollTop: 0, maxScrollY: 0 })
  return { host, app, item, selected: () => selected }
}

describe('MenuItem', () => {
  it('highlights blue when the pointer is over it', async () => {
    const { host, app, item } = mountItem()
    await flush()
    expect(item.style.backgroundColor).toBe('#00000000')
    host.pointer('pointermove', 50, 20, item.id)
    await flush()
    const hovered = host.frames.at(-1)!.roots[0]!
    expect(hovered.style.backgroundColor).toBe('#0A84FF')
    host.pointer('pointermove', 500, 500, item.id)
    await flush()
    expect(host.frames.at(-1)!.roots[0]!.style.backgroundColor).toBe('#00000000')
    app.unmount()
  })

  it('does not highlight or select when disabled', async () => {
    const { host, app, item, selected } = mountItem({ disabled: true })
    await flush()
    host.pointer('pointermove', 50, 20, item.id)
    await flush()
    expect(host.frames.at(-1)!.roots[0]!.style.backgroundColor).toBe('#00000000')
    host.clickElement(item.id)
    await flush()
    expect(selected()).toBe(0)
    app.unmount()
  })

  it('emits select on click', async () => {
    const { host, app, item, selected } = mountItem()
    await flush()
    host.clickElement(item.id)
    await flush()
    expect(selected()).toBe(1)
    app.unmount()
  })
})