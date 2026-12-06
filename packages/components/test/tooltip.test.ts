import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp } from '@vuedraw/core'
import { TestHost } from '../../core/test/helpers'
import type { NativeFrameInput, NativeNode } from '@vuedraw/renderer-interface'
import { PopperHost, overlayEntries } from '../src/popper'
import { Tooltip } from '../src/tooltip'

function collect(frame: NativeFrameInput | undefined, predicate: (node: NativeNode) => boolean): NativeNode[] {
  const result: NativeNode[] = []
  const visit = (node: NativeNode): void => {
    if (predicate(node)) result.push(node)
    node.children.forEach(visit)
  }
  frame?.roots.forEach(visit)
  return result
}

async function flush(): Promise<void> {
  await nextTick()
  await nextTick()
}

function mountTooltip(text = 'Share with others') {
  const host = new TestHost()
  const app = createApp(defineComponent({
    setup() {
      return () => h('view', {}, [
        h(Tooltip, { text }, { default: () => h('view', { style: { width: 60, height: 20 } }, 'icon') }),
        h(PopperHost),
      ])
    },
  }), host)
  app.mount()
  const frame = host.frames.at(-1)!
  const hostRoot = collect(frame, (node) => node.style.zIndex === 80)[0]!
  const anchor = collect(frame, (node) => node.layout && node.text === 'icon')[0]!
  host.layout(hostRoot.id, { x: 0, y: 0, width: 400, height: 300, scrollTop: 0, maxScrollY: 0 })
  host.layout(anchor.id, { x: 10, y: 100, width: 60, height: 20, scrollTop: 0, maxScrollY: 0 })
  return { host, app, anchor }
}

function tipOf(host: TestHost): NativeNode | undefined {
  return collect(host.frames.at(-1), (node) => node.text === 'Share with others' && node.type === 'text')[0]
}

describe('Tooltip', () => {
  beforeEach(() => {
    overlayEntries.splice(0)
    vi.useFakeTimers()
    vi.setSystemTime(10_000)
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  it('shows after the pointer rests for the delay', async () => {
    const { host, app, anchor } = mountTooltip()
    await flush()
    host.pointer('pointermove', 20, 110, anchor.id)
    await flush()
    expect(tipOf(host)).toBeUndefined()
    vi.advanceTimersByTime(600)
    await flush()
    expect(tipOf(host)).toBeTruthy()
    app.unmount()
  })

  it('hides when the pointer leaves', async () => {
    const { host, app, anchor } = mountTooltip()
    await flush()
    host.pointer('pointermove', 20, 110, anchor.id)
    await flush()
    vi.advanceTimersByTime(600)
    await flush()
    host.pointer('pointermove', 200, 200, 0)
    await flush()
    const tip = tipOf(host)!
    const panel = collect(host.frames.at(-1), (node) => node.style.backgroundColor === '#F5F5F7FA')[0]!
    host.transitionEnd(panel.id)
    await flush()
    expect(tipOf(host)).toBeUndefined()
    app.unmount()
  })

  it('shows the next tip at once within the grace period', async () => {
    const { host, app, anchor } = mountTooltip()
    await flush()
    host.pointer('pointermove', 20, 110, anchor.id)
    await flush()
    vi.advanceTimersByTime(600)
    await flush()
    host.pointer('pointermove', 200, 200, 0)
    await flush()
    vi.advanceTimersByTime(100)
    host.pointer('pointermove', 30, 110, anchor.id)
    await flush()
    expect(tipOf(host)).toBeTruthy()
    app.unmount()
  })

  it('stays hidden after a press until the pointer leaves and returns', async () => {
    const { host, app, anchor } = mountTooltip()
    await flush()
    host.pointer('pointermove', 20, 110, anchor.id)
    await flush()
    vi.advanceTimersByTime(600)
    await flush()
    host.pointer('pointerdown', 20, 110, anchor.id)
    await flush()
    vi.advanceTimersByTime(1000)
    await flush()
    const panel = collect(host.frames.at(-1), (node) => node.style.backgroundColor === '#F5F5F7FA')[0]!
    expect(panel.style.opacity).toBe(0)
    host.transitionEnd(panel.id)
    await flush()
    expect(tipOf(host)).toBeUndefined()
    host.pointer('pointermove', 200, 200, 0)
    await flush()
    host.pointer('pointermove', 20, 110, anchor.id)
    await flush()
    vi.advanceTimersByTime(600)
    await flush()
    expect(tipOf(host)).toBeTruthy()
    app.unmount()
  })

  it('places the tip above the anchor centered', async () => {
    const { host, app, anchor } = mountTooltip()
    await flush()
    host.pointer('pointermove', 20, 110, anchor.id)
    await flush()
    vi.advanceTimersByTime(600)
    await flush()
    const panel = collect(host.frames.at(-1), (node) => node.style.backgroundColor === '#F5F5F7FA')[0]!
    host.layout(panel.id, { x: 0, y: 0, width: 100, height: 20, scrollTop: 0, maxScrollY: 0 })
    await flush()
    const placed = collect(host.frames.at(-1), (node) => node.style.backgroundColor === '#F5F5F7FA')[0]!
    expect(placed.attach?.target).toBe(anchor.id)
    expect(placed.attach?.placement).toBe('top')
    expect(placed.style.pointerEvents).toBe('none')
    app.unmount()
  })
})