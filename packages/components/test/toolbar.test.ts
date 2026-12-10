import { defineComponent, h, nextTick, ref } from '@vue/runtime-core'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp } from '@vuedraw/core'
import type { NativeFrameInput, NativeNode } from '@vuedraw/renderer-interface'
import { findNativeText, TestHost } from '../../core/test/helpers'
import { Toolbar, ToolbarButton, ToolbarSeparator } from '../src/toolbar'

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

let nextSvgId = 1
beforeEach(() => {
  nextSvgId = 1
  vi.stubGlobal('__vuedrawNative', {
    parseSvg: () => JSON.stringify({ id: nextSvgId++, width: 24, height: 24 }),
  })
})
afterEach(() => { vi.unstubAllGlobals() })

function collect(frame: NativeFrameInput | undefined, predicate: (node: NativeNode) => boolean): NativeNode[] {
  const result: NativeNode[] = []
  const visit = (node: NativeNode): void => {
    if (predicate(node)) result.push(node)
    node.children.forEach(visit)
  }
  frame?.roots.forEach(visit)
  return result
}

function role(frame: NativeFrameInput | undefined, name: string): NativeNode {
  const node = collect(frame, (candidate) => candidate.accessibility?.role === name)[0]
  expect(node).toBeDefined()
  return node!
}

describe('Toolbar', () => {
  it('renders a labelled button with button semantics and emits click', async () => {
    const host = new TestHost()
    const clicked = vi.fn()
    const app = createApp(defineComponent({
      setup() {
        return () => h(Toolbar, { gap: 6 }, {
          default: () => [
            h(ToolbarButton, { icon: 'bold', label: 'Bold', onClick: clicked }),
            h(ToolbarSeparator),
          ],
        })
      },
    }), host)
    app.mount()
    await flushRender()

    const frame = host.frames.at(-1)
    expect(frame?.roots[0]?.style.flexDirection).toBe('row')
    expect(frame?.roots[0]?.style.gap).toBe(6)
    const button = role(frame, 'button')
    expect(button.accessibility).toMatchObject({ role: 'button', label: 'Bold', focusable: true })
    expect(findNativeText(frame, 'Bold')).toBeDefined()

    host.clickElement(button.id)
    expect(clicked).toHaveBeenCalledTimes(1)

    host.keyDown('Tab')
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(button.id)
    host.keyDown('Enter')
    host.keyDown(' ')
    expect(clicked).toHaveBeenCalledTimes(3)
    app.unmount()
  })

  it('uses the tooltip as the accessible name for icon-only buttons', async () => {
    const host = new TestHost()
    const app = createApp(defineComponent({
      setup() {
        return () => h(ToolbarButton, { icon: 'bold', tooltip: 'Bold' })
      },
    }), host)
    app.mount()
    await flushRender()

    const button = role(host.frames.at(-1), 'button')
    expect(button.accessibility).toMatchObject({ role: 'button', label: 'Bold' })
    expect(findNativeText(host.frames.at(-1), 'Bold')).toBeUndefined()
    app.unmount()
  })

  it('does not emit while disabled', async () => {
    const host = new TestHost()
    const clicked = vi.fn()
    const app = createApp(defineComponent({
      setup() {
        return () => h(ToolbarButton, { label: 'Save', disabled: true, onClick: clicked })
      },
    }), host)
    app.mount()
    await flushRender()

    const button = role(host.frames.at(-1), 'button')
    expect(button.accessibility).toMatchObject({ disabled: true })
    host.clickElement(button.id)
    host.keyDown('Tab')
    host.keyDown('Enter')
    expect(clicked).not.toHaveBeenCalled()
    app.unmount()
  })

  it('inherits size and direction from the toolbar', async () => {
    const host = new TestHost()
    const app = createApp(defineComponent({
      setup() {
        return () => h(Toolbar, { direction: 'column', size: 'sm' }, {
          default: () => [
            h(ToolbarButton, { label: 'Save' }),
            h(ToolbarSeparator),
          ],
        })
      },
    }), host)
    app.mount()
    await flushRender()

    const frame = host.frames.at(-1)
    expect(frame?.roots[0]?.style.flexDirection).toBe('column')
    const button = role(frame, 'button')
    expect(button.style.height).toBe(26)
    const separator = collect(frame, (node) => node.style.height === 1 && node.style.width === 14)[0]
    expect(separator).toBeDefined()
    app.unmount()
  })

  it('reflects active state in the background', async () => {
    const host = new TestHost()
    const active = ref(false)
    const app = createApp(defineComponent({
      setup() {
        return () => h(ToolbarButton, { label: 'Bold', active: active.value })
      },
    }), host)
    app.mount()
    await flushRender()
    const before = role(host.frames.at(-1), 'button').style.backgroundColor

    active.value = true
    await flushRender()
    const after = role(host.frames.at(-1), 'button').style.backgroundColor
    expect(before).not.toBe(after)
    expect(after).toBe('#2563eb1f')
    app.unmount()
  })
})
