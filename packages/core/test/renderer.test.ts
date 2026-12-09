import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { ref } from '@vue/reactivity'
import { describe, expect, it } from 'vitest'
import { createApp } from '../src/renderer'
import { findNativeText, nativeText, TestHost } from './helpers'

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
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
    expect(nativeText(host.frames.at(-1))).toEqual(['0', 'A'])

    count.value = 1
    await flushRender()
    expect(nativeText(host.frames.at(-1))).toEqual(['1', 'A'])

    visible.value = false
    items.value = ['B', 'C']
    await flushRender()
    expect(nativeText(host.frames.at(-1))).toEqual(['B', 'C'])

    const frameCount = host.frames.length
    app.unmount()
    items.value = ['D']
    await flushRender()
    expect(host.frames).toHaveLength(frameCount)
  })

  it('sends patchTree for localized style updates after the first frame', async () => {
    const host = new TestHost()
    const color = ref('#111827')
    const component = defineComponent({
      setup() {
        return () => h('view', [
          h('text', { style: { color: color.value } }, 'static'),
        ])
      },
    })
    const app = createApp(component, host)
    app.mount()
    expect(host.patches).toHaveLength(0)
    expect(host.frames).toHaveLength(1)

    color.value = '#ff0000'
    await flushRender()
    expect(host.patches.length).toBeGreaterThan(0)
    expect(host.patches.at(-1)?.upserts).toEqual([
      expect.objectContaining({ id: expect.any(Number), style: expect.objectContaining({ color: '#ff0000' }) }),
    ])
    expect(nativeText(host.frames.at(-1))).toEqual(['static'])
    app.unmount()
  })

  it('serializes selectable scopes and explicit opt-outs', () => {
    const host = new TestHost()
    const component = defineComponent({
      setup() {
        return () => h('view', { selectable: true }, [
          h('text', { selectable: false }, 'excluded'),
          h('text', 'included'),
        ])
      },
    })
    const app = createApp(component, host)
    app.mount()
    const root = host.frames.at(-1)?.roots[0]
    expect(root?.selectable).toBe(true)
    expect(root?.children.map((node) => node.selectable)).toEqual([false, null])
    app.unmount()
  })

  it('treats Vue bare selectable attrs as enabled', () => {
    const host = new TestHost()
    const component = defineComponent({
      setup() {
        return () => h('view', { selectable: '' }, [
          h('text', { selectable: '' }, 'bare'),
          h('text', { selectable: false }, 'excluded'),
        ])
      },
    })
    const app = createApp(component, host)
    app.mount()
    const root = host.frames.at(-1)?.roots[0]
    expect(root?.selectable).toBe(true)
    expect(root?.children.map((node) => node.selectable)).toEqual([true, false])
    app.unmount()
  })

  it('keeps click handlers addressable inside unchanged subtrees', async () => {
    const host = new TestHost()
    const count = ref(0)
    const ticks = ref(0)
    const component = defineComponent({
      setup() {
        return () => h('view', [
          h('button', { onClick: () => { count.value += 1 } }, 'increment'),
          h('text', String(ticks.value)),
        ])
      },
    })
    const app = createApp(component, host)
    app.mount()
    const button = findNativeText(host.frames.at(-1), 'increment')!
    ticks.value += 1
    await flushRender()
    host.clickElement(button.id)
    await flushRender()
    expect(count.value).toBe(1)
    app.unmount()
  })

  it('serializes implicit and custom accessibility metadata', () => {
    const host = new TestHost()
    const component = defineComponent({
      setup() {
        return () => h('view', [
          h('button', 'Save'),
          h('input', { placeholder: 'Name' }),
          h('view', {
            focusable: true,
            tabStop: false,
            accessibility: {
              role: 'checkbox',
              label: 'Accept terms',
              description: 'Required to continue',
              checked: false,
            },
          }),
        ])
      },
    })
    const app = createApp(component, host)
    app.mount()

    const root = host.frames.at(-1)?.roots[0]
    expect(root?.accessibility).toBeUndefined()
    expect(root?.children[0]?.accessibility).toMatchObject({
      role: 'button', focusable: true, tabStop: true,
    })
    expect(root?.children[1]?.accessibility).toMatchObject({
      role: 'textField', focusable: true,
    })
    expect(root?.children[2]?.accessibility).toMatchObject({
      role: 'checkbox',
      label: 'Accept terms',
      description: 'Required to continue',
      checked: false,
      focusable: true,
      tabStop: false,
    })
    app.unmount()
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

    const button = findNativeText(host.frames.at(-1), '0')
    expect(button).toBeDefined()
    host.clickElement(button!.id)
    await flushRender()
    expect(nativeText(host.frames.at(-1))).toEqual(['1'])

    host.resizeTo(640, 480)
    await flushRender()
    expect(host.viewport).toEqual({ width: 640, height: 480 })

    app.unmount()
  })
})
