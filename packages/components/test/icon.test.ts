import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createApp } from '@vuedraw/core'
import { findNativeType, TestHost } from '../../core/test/helpers'
import { Icon, mustParseSvg, parseSvg } from '../src/icon'
import { ICON_SVGS } from '../src/icons'

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

let nextId = 1

function bridgeParseSvg(): void {
  nextId = 1
  vi.stubGlobal('__vuedrawNative', {
    parseSvg: (data: string) => {
      if (!data.includes('<svg')) throw new Error('invalid svg')
      const id = nextId++
      return JSON.stringify({ id, width: 24, height: 24 })
    },
  })
}

afterEach(() => { vi.unstubAllGlobals() })

describe('Icon', () => {
  it('parses SVG once and renders an icon host node', async () => {
    bridgeParseSvg()
    const host = new TestHost()
    const parsed = parseSvg(ICON_SVGS.bold)
    expect(parsed.width).toBe(24)
    expect(parsed.height).toBe(24)
    expect(parsed.id).toBeGreaterThan(0)
    expect(parseSvg(ICON_SVGS.bold).id).toBe(parsed.id)

    const app = createApp(defineComponent({
      setup() {
        return () => h(Icon, { src: parsed, size: 18, color: '#ff0000' })
      },
    }), host)
    app.mount()
    await flushRender()

    const node = findNativeType(host.frames.at(-1), 'icon')
    expect(node).toBeDefined()
    expect(node!.src).toBe(String(parsed.id))
    expect(node!.style.width).toBe(18)
    expect(node!.style.height).toBe(18)
    expect(node!.style.color).toBe('#ff0000')
    app.unmount()
  })

  it('resolves builtin names through the Lucide registry', async () => {
    bridgeParseSvg()
    const host = new TestHost()
    const app = createApp(defineComponent({
      setup() {
        return () => h(Icon, { name: 'link', size: 16, color: '#374151' })
      },
    }), host)
    app.mount()
    await flushRender()

    const node = findNativeType(host.frames.at(-1), 'icon')
    expect(node).toBeDefined()
    expect(node!.src).toMatch(/^\d+$/)
    expect(node!.style.width).toBe(16)
    expect(node!.style.color).toBe('#374151')
    app.unmount()
  })

  it('mustParseSvg throws without a host bridge', () => {
    expect(() => mustParseSvg('<svg></svg>')).toThrow(/native host/)
  })
})
