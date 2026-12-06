import { defineComponent, h, nextTick, ref } from '@vue/runtime-core'
import { beforeEach, describe, expect, it } from 'vitest'
import { createApp } from '@vuedraw/core'
import { TestHost } from '../../core/test/helpers'
import type { NativeFrameInput, NativeNode } from '@vuedraw/renderer-interface'
import { PopperHost, overlayEntries } from '../src/popper'
import { ContextMenu, type ContextMenuItem } from '../src/context-menu'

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

const items: ContextMenuItem[] = [
  { label: 'Copy', value: 'copy', shortcut: '⌘C' },
  { label: 'Paste', value: 'paste' },
  { separator: true },
  { label: 'Delete', value: 'delete', disabled: true },
]

function mountMenu() {
  const host = new TestHost()
  const selected = ref<ContextMenuItem | null>(null)
  const openEvents = ref<boolean[]>([])
  const app = createApp(defineComponent({
    setup() {
      return () => h('view', {}, [
        h(ContextMenu, {
          items,
          onSelect: (item: ContextMenuItem) => { selected.value = item },
          'onUpdate:open': (open: boolean) => { openEvents.value.push(open) },
        }, {
          default: () => h('view', { style: { width: 200, height: 100 } }, [h('text', 'content')]),
        }),
        h(PopperHost),
      ])
    },
  }), host)
  app.mount()
  const frame = host.frames.at(-1)!
  const hostRoot = collect(frame, (node) => node.style.zIndex === 80)[0]!
  const content = collect(frame, (node) => node.style.width === 200)[0]!
  host.layout(hostRoot.id, { x: 0, y: 0, width: 400, height: 300, scrollTop: 0, maxScrollY: 0 })
  return { host, selected, openEvents, app, content }
}

function panelOf(host: TestHost): NativeNode | undefined {
  return collect(host.frames.at(-1), (node) => node.style.backgroundColor === '#FFFFFFFA')[0]
}

function itemOf(host: TestHost, label: string): NativeNode | undefined {
  return collect(host.frames.at(-1), (node) => node.text.includes(label) && node.type === 'view' && node.style.height === 30)[0]
}

describe('ContextMenu', () => {
  it('opens at the pointer on contextmenu', async () => {
    const { host, content, app } = mountMenu()
    await flushRender()
    host.pointer('contextmenu', 120, 80, content.id)
    await flushRender()
    expect(overlayEntries).toHaveLength(1)
    expect(overlayEntries[0]!.anchor).toEqual({ x: 120, y: 80, width: 0, height: 0 })
    const panel = panelOf(host)!
    expect(panel).toBeTruthy()
    expect(panel.attach).toBeUndefined()
    host.layout(panel.id, { x: 0, y: 0, width: 180, height: 105, scrollTop: 0, maxScrollY: 0 })
    await flushRender()
    const placed = panelOf(host)!
    expect(placed.style.left).toBe(120)
    expect(placed.style.top).toBe(80)
    expect(itemOf(host, 'Copy')).toBeTruthy()
    expect(itemOf(host, 'Paste')).toBeTruthy()
    app.unmount()
  })

  it('flips above the pointer near the bottom edge', async () => {
    const { host, content, app } = mountMenu()
    await flushRender()
    host.pointer('contextmenu', 120, 290, content.id)
    await flushRender()
    const panel = panelOf(host)!
    host.layout(panel.id, { x: 0, y: 0, width: 180, height: 105, scrollTop: 0, maxScrollY: 0 })
    await flushRender()
    const placed = panelOf(host)!
    expect(placed.style.top).toBe(290 - 105)
    app.unmount()
  })

  it('emits select with the item and closes', async () => {
    const { host, content, selected, openEvents, app } = mountMenu()
    await flushRender()
    host.pointer('contextmenu', 120, 80, content.id)
    await flushRender()
    const copy = itemOf(host, 'Copy')!
    expect(copy.text).toContain('⌘C')
    host.clickElement(copy.id)
    await flushRender()
    expect(selected.value).toEqual(items[0])
    expect(openEvents.value).toEqual([true, false])
    const panel = panelOf(host)!
    host.transitionEnd(panel.id)
    await flushRender()
    expect(panelOf(host)).toBeUndefined()
    app.unmount()
  })

  it('ignores disabled items', async () => {
    const { host, content, selected, app } = mountMenu()
    await flushRender()
    host.pointer('contextmenu', 120, 80, content.id)
    await flushRender()
    host.clickElement(itemOf(host, 'Delete')!.id)
    await flushRender()
    expect(selected.value).toBeNull()
    expect(panelOf(host)).toBeTruthy()
    app.unmount()
  })

  it('moves the highlight with arrows, skipping separators and disabled items', async () => {
    const { host, content, selected, app } = mountMenu()
    await flushRender()
    host.pointer('contextmenu', 120, 80, content.id)
    await flushRender()
    host.keyDown('ArrowDown')
    await flushRender()
    expect(itemOf(host, 'Copy')!.style.backgroundColor).toBe('#0A84FF')
    host.keyDown('ArrowDown')
    await flushRender()
    expect(itemOf(host, 'Paste')!.style.backgroundColor).toBe('#0A84FF')
    host.keyDown('ArrowDown')
    await flushRender()
    expect(itemOf(host, 'Copy')!.style.backgroundColor).toBe('#0A84FF')
    host.keyDown('Enter')
    await flushRender()
    expect(selected.value).toEqual(items[0])
    app.unmount()
  })

  it('closes on Escape and on outside press', async () => {
    const { host, content, openEvents, app } = mountMenu()
    await flushRender()
    host.pointer('contextmenu', 120, 80, content.id)
    await flushRender()
    host.keyDown('Escape')
    await flushRender()
    expect(openEvents.value).toEqual([true, false])
    let panel = panelOf(host)!
    host.transitionEnd(panel.id)
    await flushRender()

    host.pointer('contextmenu', 120, 80, content.id)
    await flushRender()
    const catcher = collect(host.frames.at(-1), (node) =>
      node.style.position === 'absolute' && node.style.pointerEvents === 'auto' && node.style.backgroundColor === undefined)[0]!
    host.clickElement(catcher.id)
    await flushRender()
    expect(openEvents.value).toEqual([true, false, true, false])
    panel = panelOf(host)!
    host.transitionEnd(panel.id)
    await flushRender()
    expect(panelOf(host)).toBeUndefined()
    app.unmount()
  })
})