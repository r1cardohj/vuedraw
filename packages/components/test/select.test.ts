import { defineComponent, h, nextTick, ref } from '@vue/runtime-core'
import { describe, expect, it, beforeEach } from 'vitest'
import { createApp } from '@vuedraw/core'
import { TestHost } from '../../core/test/helpers'
import type { NativeFrameInput, NativeNode } from '@vuedraw/renderer-interface'
import { PopperHost, overlayEntries } from '../src/popper'
import { Select, type SelectOption } from '../src/select'

beforeEach(() => { overlayEntries.splice(0) })

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

function collect(frame: NativeFrameInput | undefined, predicate: (node: NativeNode) => boolean): NativeNode[] {
  const result: NativeNode[] = []
  const visit = (node: NativeNode): void => {
    if (predicate(node)) result.push(node)
    node.children.forEach(visit)
  }
  frame?.roots.forEach(visit)
  return result
}

const options: SelectOption[] = [
  { label: 'Alpha', value: 'a' },
  { label: 'Beta', value: 'b' },
  { label: 'Gamma', value: 'c' },
]

function mountSelect(initial: string | null, extra: SelectOption[] = []) {
  const host = new TestHost()
  const value = ref<string | number | null>(initial)
  const app = createApp(defineComponent({
    setup() {
      return () => h('view', {}, [
        h(Select, {
          modelValue: value.value,
          options: [...options, ...extra],
          'onUpdate:modelValue': (next: string | number) => { value.value = next },
        }),
        h(PopperHost),
      ])
    },
  }), host)
  app.mount()
  const frame = host.frames.at(-1)!
  const hostRoot = collect(frame, (node) => node.style.zIndex === 80)[0]!
  const trigger = collect(frame, (node) => node.style.backgroundColor === '#78788024' && node.layout)[0]!
  host.layout(hostRoot.id, { x: 0, y: 0, width: 400, height: 300, scrollTop: 0, maxScrollY: 0 })
  host.layout(trigger.id, { x: 100, y: 50, width: 180, height: 28, scrollTop: 0, maxScrollY: 0 })
  return { host, value, app, trigger }
}

function itemOf(host: TestHost, label: string): NativeNode | undefined {
  return collect(host.frames.at(-1), (node) => node.text.includes(label) && node.type === 'view' && node.style.height === 30)[0]
}

describe('Select', () => {
  it('shows the selected label and a chevron badge', () => {
    const { host, app } = mountSelect('b')
    const trigger = collect(host.frames.at(-1), (node) => node.style.backgroundColor === '#78788024')[0]!
    expect(trigger.text).toContain('Beta')
    const badge = collect(host.frames.at(-1), (node) => node.style.backgroundColor === '#78788033' && node.style.width === 18)[0]
    expect(badge).toBeTruthy()
    app.unmount()
  })

  it('opens the menu over the trigger with the selected item aligned', async () => {
    const { host, trigger, app } = mountSelect('b')
    await flushRender()
    host.clickElement(trigger.id)
    await flushRender()
    const panel = collect(host.frames.at(-1), (node) => node.style.backgroundColor === '#FFFFFFFA')[0]!
    expect(panel).toBeTruthy()
    host.layout(panel.id, { x: 0, y: 0, width: 180, height: 102, scrollTop: 0, maxScrollY: 0 })
    await flushRender()
    const placed = collect(host.frames.at(-1), (node) => node.style.backgroundColor === '#FFFFFFFA')[0]!
    expect(placed.attach?.target).toBe(trigger.id)
    expect(placed.attach?.placement).toBe('overlay')
    expect(itemOf(host, 'Alpha')).toBeTruthy()
    expect(itemOf(host, 'Gamma')).toBeTruthy()
    app.unmount()
  })

  it('marks the selected item with a check', async () => {
    const { host, trigger, app } = mountSelect('b')
    await flushRender()
    host.clickElement(trigger.id)
    await flushRender()
    const checks = collect(host.frames.at(-1), (node) => node.text === '✓')
    expect(checks.map((node) => node.style.opacity)).toEqual([0, 1, 0])
    app.unmount()
  })

  it('selects an item and closes', async () => {
    const { host, value, trigger, app } = mountSelect('b')
    await flushRender()
    host.clickElement(trigger.id)
    await flushRender()
    const gamma = itemOf(host, 'Gamma')!
    host.clickElement(gamma.id)
    await flushRender()
    expect(value.value).toBe('c')
    const panel = collect(host.frames.at(-1), (node) => node.style.backgroundColor === '#FFFFFFFA')[0]!
    host.transitionEnd(panel.id)
    await flushRender()
    expect(collect(host.frames.at(-1), (node) => node.style.backgroundColor === '#FFFFFFFA')).toHaveLength(0)
    app.unmount()
  })

  it('moves the highlight with arrow keys and selects with Enter', async () => {
    const { host, value, trigger, app } = mountSelect('b')
    await flushRender()
    host.clickElement(trigger.id)
    await flushRender()
    host.keyDown('ArrowDown')
    await flushRender()
    const gamma = itemOf(host, 'Gamma')!
    expect(gamma.style.backgroundColor).toBe('#0A84FF')
    const menu = collect(host.frames.at(-1), (node) => node.style.backgroundColor === '#FFFFFFFA')[0]!
    expect(menu.style.alignItems).toBe('stretch')
    host.keyDown('Enter')
    await flushRender()
    expect(value.value).toBe('c')
    app.unmount()
  })

  it('skips disabled options and separators with the keyboard', async () => {
    const { host, value, trigger, app } = mountSelect('c', [
      { separator: true },
      { label: 'Locked', value: 'x', disabled: true },
      { label: 'Delta', value: 'd' },
    ])
    await flushRender()
    host.clickElement(trigger.id)
    await flushRender()
    host.keyDown('ArrowDown')
    await flushRender()
    const delta = itemOf(host, 'Delta')!
    expect(delta.style.backgroundColor).toBe('#0A84FF')
    host.keyDown('Enter')
    await flushRender()
    expect(value.value).toBe('d')
    app.unmount()
  })

  it('opens below the trigger when nothing is selected', async () => {
    const { host, trigger, app } = mountSelect(null)
    await flushRender()
    host.clickElement(trigger.id)
    await flushRender()
    const panel = collect(host.frames.at(-1), (node) => node.style.backgroundColor === '#FFFFFFFA')[0]!
    host.layout(panel.id, { x: 0, y: 0, width: 180, height: 102, scrollTop: 0, maxScrollY: 0 })
    await flushRender()
    const placed = collect(host.frames.at(-1), (node) => node.style.backgroundColor === '#FFFFFFFA')[0]!
    expect(placed.attach?.placement).toBe('bottom-start')
    expect(placed.attach?.target).toBe(trigger.id)
    app.unmount()
  })
})