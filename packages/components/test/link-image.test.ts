import { afterEach, describe, expect, it } from 'vitest'
import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { createApp } from '@vuedraw/core'
import { findNativeText, findNativeType, TestHost } from '../../core/test/helpers'
import { Image } from '../src/image'
import { Link } from '../src/link'
import { Markdown } from '../src/markdown'

const original = globalThis.__vuedrawNative

afterEach(() => {
  globalThis.__vuedrawNative = original
})

async function flush(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

describe('Link', () => {
  it('renders a link span and opens safe URLs on click', async () => {
    const calls: { method: string; payload: unknown }[] = []
    globalThis.__vuedrawNative = {
      async invoke(method, value) {
        calls.push({ method, payload: JSON.parse(value) })
        return '{}'
      },
    } as typeof globalThis.__vuedrawNative
    const host = new TestHost()
    const app = createApp(defineComponent({
      setup() {
        return () => h(Link, { href: 'https://example.com' }, () => 'the guide')
      },
    }), host)
    app.mount()
    const node = findNativeText(host.frames.at(-1), 'the guide')
    expect(node).toBeDefined()
    expect(JSON.parse(node!.spans)).toEqual([{ end: 9, color: '#0969da', url: 'https://example.com' }])
    host.clickElement(node!.id)
    await flush()
    expect(calls).toEqual([{ method: 'os.openURL', payload: { url: 'https://example.com' } }])
  })

  it('does not open unsafe schemes', async () => {
    const calls: string[] = []
    globalThis.__vuedrawNative = {
      async invoke(method, _value) {
        calls.push(method)
        return '{}'
      },
    } as typeof globalThis.__vuedrawNative
    const host = new TestHost()
    const app = createApp(defineComponent({
      setup() {
        return () => h(Link, { href: 'javascript:alert(1)' }, () => 'bad')
      },
    }), host)
    app.mount()
    const node = findNativeText(host.frames.at(-1), 'bad')
    host.clickElement(node!.id)
    await flush()
    expect(calls).toEqual([])
  })
})

describe('Image', () => {
  it('shows alt until loaded, then scales to maxWidth', async () => {
    globalThis.__vuedrawNative = {
      async invoke(method, _value) {
        if (method === 'image.load') return JSON.stringify({ width: 200, height: 100 })
        return '{}'
      },
    } as typeof globalThis.__vuedrawNative
    const host = new TestHost()
    const app = createApp(defineComponent({
      setup() {
        return () => h(Image, { src: 'data:image/png;base64,AA', alt: 'pic', maxWidth: 150 })
      },
    }), host)
    app.mount()
    expect(findNativeText(host.frames.at(-1), 'pic')).toBeDefined()
    await flush()
    const node = findNativeType(host.frames.at(-1), 'image')
    expect(node).toBeDefined()
    expect(node!.src).toBe('data:image/png;base64,AA')
    expect(node!.style.width).toBe(150)
    expect(node!.style.height).toBe(75)
  })

  it('renders image-only paragraphs as images', async () => {
    globalThis.__vuedrawNative = {
      async invoke(method, _value) {
        if (method === 'markdown.parse') {
          return JSON.stringify({
            kind: 'document',
            children: [{
              kind: 'paragraph',
              children: [{ kind: 'image', url: 'data:image/png;base64,AA', children: [{ kind: 'text', text: 'pic' }] }],
            }],
          })
        }
        if (method === 'image.load') return JSON.stringify({ width: 200, height: 100 })
        return '{}'
      },
    } as typeof globalThis.__vuedrawNative
    const host = new TestHost()
    const app = createApp(defineComponent({
      setup() {
        return () => h(Markdown, { source: '![pic](data:image/png;base64,AA)', debounceMs: 0 })
      },
    }), host)
    app.mount()
    await flush()
    await flush()
    const list = host.frames.at(-1)?.roots[0]
    expect(list).toBeDefined()
    host.layout(list!.id, { x: 0, y: 0, width: 400, height: 300, scrollTop: 0, maxScrollY: 0 })
    await flush()
    const node = findNativeType(host.frames.at(-1), 'image')
    expect(node).toBeDefined()
    expect(node!.style.width).toBe(200)
  })
})
