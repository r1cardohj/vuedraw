import { defineComponent, h, nextTick, ref } from '@vue/runtime-core'
import { describe, expect, it } from 'vitest'
import { createApp } from '@vuedraw/core'
import { TestHost } from '../../core/test/helpers'
import type { NativeFrameInput, NativeNode } from '@vuedraw/renderer-interface'
import { computePosition, Popper, PopperHost, useAnchor, type Rect } from '../src/popper'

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

const anchor: Rect = { x: 100, y: 50, width: 80, height: 28 }
const viewport = { width: 400, height: 300 }

describe('computePosition', () => {
  it('places below the anchor with the offset gap', () => {
    const result = computePosition(anchor, { width: 120, height: 90 }, viewport, { placement: 'bottom-start' })
    expect(result.x).toBe(100)
    expect(result.y).toBe(84)
    expect(result.placement).toBe('bottom-start')
    expect(result.maxHeight).toBe(300 - 4 - 84)
  })

  it('flips above when below lacks room', () => {
    const low: Rect = { x: 100, y: 260, width: 80, height: 28 }
    const result = computePosition(low, { width: 120, height: 90 }, viewport, { placement: 'bottom-start' })
    expect(result.placement).toBe('top-start')
    expect(result.y).toBe(260 - 6 - 90)
  })

  it('keeps the requested side when the opposite has less room', () => {
    const high: Rect = { x: 100, y: 10, width: 80, height: 28 }
    const result = computePosition(high, { width: 120, height: 400 }, viewport, { placement: 'bottom-start' })
    expect(result.placement).toBe('bottom-start')
    expect(result.y).toBe(4)
  })

  it('shifts along the cross axis to keep the edge margin', () => {
    const right: Rect = { x: 350, y: 50, width: 80, height: 28 }
    const result = computePosition(right, { width: 120, height: 90 }, viewport, { placement: 'bottom-start' })
    expect(result.x).toBe(400 - 4 - 120)
  })

  it('centers a bare side placement on the anchor', () => {
    const high: Rect = { x: 100, y: 200, width: 80, height: 28 }
    const result = computePosition(high, { width: 120, height: 90 }, viewport, { placement: 'top' })
    expect(result.x).toBe(100 + (80 - 120) / 2)
    expect(result.y).toBe(200 - 6 - 90)
  })

  it('places beside the anchor for left and right', () => {
    const right = computePosition(anchor, { width: 120, height: 90 }, viewport, { placement: 'right-start' })
    expect(right.x).toBe(186)
    expect(right.y).toBe(50)
    const leftAnchor: Rect = { x: 200, y: 100, width: 80, height: 28 }
    const left = computePosition(leftAnchor, { width: 120, height: 90 }, viewport, { placement: 'left-end' })
    expect(left.x).toBe(200 - 6 - 120)
    expect(left.y).toBe(100 + 28 - 90)
  })

  it('aligns the overlay point on the anchor top-left', () => {
    const result = computePosition(anchor, { width: 180, height: 120 }, viewport, { placement: 'overlay', overlayOffset: 31 })
    expect(result.x).toBe(100)
    expect(result.y).toBe(19)
  })

  it('shifts an overlay that would leave the window', () => {
    const low: Rect = { x: 100, y: 20, width: 80, height: 28 }
    const result = computePosition(low, { width: 180, height: 200 }, viewport, { placement: 'overlay', overlayOffset: 60 })
    expect(result.y).toBe(4)
  })
})

describe('useAnchor', () => {
  it('does not publish rect changes while inactive', async () => {
    const active = ref(false)
    const anchor = useAnchor(() => active.value)
    anchor.update({ x: 10, y: 50, width: 80, height: 28, scrollTop: 0, maxScrollY: 0 })
    await nextTick()
    expect(anchor.rect.value).toBeNull()
    anchor.update({ x: 10, y: 300, width: 80, height: 28, scrollTop: 0, maxScrollY: 0 })
    await nextTick()
    expect(anchor.rect.value).toBeNull()
    active.value = true
    await nextTick()
    expect(anchor.rect.value).toEqual({ x: 10, y: 300, width: 80, height: 28 })
  })
})

describe('Popper', () => {
  function mountPopper() {
    const host = new TestHost()
    const open = ref(false)
    const app = createApp(defineComponent({
      setup() {
        const trigger = useAnchor()
        return () => h('view', {}, [
          h('view', { onLayout: trigger.update, onClick: () => { open.value = !open.value } }, 'trigger'),
          h(Popper, {
            open: open.value,
            anchor: trigger.rect.value,
            panelStyle: { backgroundColor: '#F5F5F7F2' },
            'onUpdate:open': (value: boolean) => { open.value = value },
          }, { default: () => h('text', {}, 'menu item') }),
          h(PopperHost),
        ])
      },
    }), host)
    app.mount()
    return { host, open, app }
  }

  function layoutFixture(host: TestHost): { hostRoot: NativeNode; trigger: NativeNode } {
    const frame = host.frames.at(-1)!
    const hostRoot = collect(frame, (node) => node.style.zIndex === 80)[0]!
    const trigger = collect(frame, (node) => node.text === 'trigger' && node.layout)[0]!
    host.layout(hostRoot.id, { x: 0, y: 0, width: 400, height: 300, scrollTop: 0, maxScrollY: 0 })
    host.layout(trigger.id, { x: 100, y: 50, width: 80, height: 28, scrollTop: 0, maxScrollY: 0 })
    return { hostRoot, trigger }
  }

  function panelOf(host: TestHost): NativeNode | undefined {
    return collect(host.frames.at(-1), (node) => node.style.backgroundColor === '#F5F5F7F2')[0]
  }

  it('renders the panel at the computed position once measured', async () => {
    const { host, open, app } = mountPopper()
    const { trigger } = layoutFixture(host)
    await flushRender()
    host.clickElement(trigger.id)
    open.value = true
    await flushRender()
    const panel = panelOf(host)!
    expect(panel).toBeTruthy()
    expect(panel.style.opacity).toBe(0)
    host.layout(panel.id, { x: 0, y: 0, width: 120, height: 90, scrollTop: 0, maxScrollY: 0 })
    await flushRender()
    const placed = panelOf(host)!
    expect(placed.style.left).toBe(100)
    expect(placed.style.top).toBe(84)
    expect(placed.style.opacity).toBe(1)
    app.unmount()
  })

  it('closes on an outside press without swallowing it', async () => {
    const { host, open, app } = mountPopper()
    const { trigger } = layoutFixture(host)
    await flushRender()
    open.value = true
    await flushRender()
    const panel = panelOf(host)!
    host.layout(panel.id, { x: 0, y: 0, width: 120, height: 90, scrollTop: 0, maxScrollY: 0 })
    await flushRender()
    host.pointer('pointerdown', 5, 5, trigger.id)
    await flushRender()
    expect(open.value).toBe(false)
    app.unmount()
  })

  it('stays open on a press inside the panel or anchor', async () => {
    const { host, open, app } = mountPopper()
    const { trigger } = layoutFixture(host)
    await flushRender()
    open.value = true
    await flushRender()
    const panel = panelOf(host)!
    host.layout(panel.id, { x: 0, y: 0, width: 120, height: 90, scrollTop: 0, maxScrollY: 0 })
    await flushRender()
    host.pointer('pointerdown', 110, 60, trigger.id)
    host.pointer('pointerdown', 120, 100, panel.id)
    await flushRender()
    expect(open.value).toBe(true)
    app.unmount()
  })

  it('flips above when the anchor is near the bottom edge', async () => {
    const { host, open, app } = mountPopper()
    const frame = host.frames.at(-1)!
    const hostRoot = collect(frame, (node) => node.style.zIndex === 80)[0]!
    const trigger = collect(frame, (node) => node.text === 'trigger' && node.layout)[0]!
    host.layout(hostRoot.id, { x: 0, y: 0, width: 400, height: 300, scrollTop: 0, maxScrollY: 0 })
    host.layout(trigger.id, { x: 100, y: 260, width: 80, height: 28, scrollTop: 0, maxScrollY: 0 })
    await flushRender()
    open.value = true
    await flushRender()
    const panel = panelOf(host)!
    host.layout(panel.id, { x: 0, y: 0, width: 120, height: 90, scrollTop: 0, maxScrollY: 0 })
    await flushRender()
    const placed = panelOf(host)!
    expect(placed.style.top).toBe(260 - 6 - 90)
    app.unmount()
  })

  it('closes on Escape', async () => {
    const { host, open, app } = mountPopper()
    layoutFixture(host)
    await flushRender()
    open.value = true
    await flushRender()
    host.keyDown('Escape')
    await flushRender()
    expect(open.value).toBe(false)
    app.unmount()
  })
})