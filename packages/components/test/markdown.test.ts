import { afterEach, describe, expect, it } from 'vitest'
import { defineComponent, h, nextTick, ref } from '@vue/runtime-core'
import { createApp } from '@vuedraw/core'
import { findNativeText, TestHost } from '../../core/test/helpers'
import { inlineContent, Markdown, type MdNode } from '../src/markdown'

const original = globalThis.__vuedrawNative

afterEach(() => {
  globalThis.__vuedrawNative = original
})

async function flush(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

interface Run {
  text: string
  weight?: number
  italic?: boolean
  family?: string
  color?: string
  background?: string
  backgroundRadius?: number
  paddingX?: number
  underline?: boolean
  strikethrough?: boolean
  url?: string
}

function runs(node: MdNode): Run[] {
  const { text, spans } = inlineContent(node)
  const runes = Array.from(text)
  const out: Run[] = []
  let from = 0
  for (const span of spans) {
    const { end, ...style } = span
    out.push({ text: runes.slice(from, end).join(''), ...style })
    from = end
  }
  expect(from).toBe(runes.length)
  return out
}

describe('Markdown', () => {
  async function mountPreview(selectable?: boolean): Promise<TestHost> {
    globalThis.__vuedrawNative = {
      async invoke(method, _value) {
        if (method === 'markdown.parse') {
          return JSON.stringify({
            kind: 'document',
            children: [
              { kind: 'paragraph', children: [{ kind: 'text', text: 'First paragraph' }] },
              { kind: 'paragraph', children: [{ kind: 'text', text: 'Second paragraph' }] },
            ],
          })
        }
        return '{}'
      },
    } as typeof globalThis.__vuedrawNative
    const host = new TestHost()
    const app = createApp(defineComponent({
      setup() {
        return () => h(Markdown, { source: 'preview', ...(selectable === undefined ? {} : { selectable }) })
      },
    }), host)
    app.mount()
    await flush()
    return host
  }

  async function mountDocumentPreview(initial: MdNode[]): Promise<{
    host: TestHost
    update(blocks: MdNode[]): Promise<void>
  }> {
    const source = ref('initial')
    let current = initial
    globalThis.__vuedrawNative = {
      async invoke(method, _value) {
        if (method === 'markdown.parse') {
          return JSON.stringify({ kind: 'document', children: current })
        }
        return '{}'
      },
    } as typeof globalThis.__vuedrawNative
    const host = new TestHost()
    const app = createApp(defineComponent({
      setup: () => () => h(Markdown, { source: source.value }),
    }), host)
    app.mount()
    await flush()
    return {
      host,
      async update(next: MdNode[]): Promise<void> {
        current = next
        source.value += '\n'
        await flush()
        await flush()
      },
    }
  }

  it('uses one selectable scope for all preview paragraphs by default', async () => {
    const host = await mountPreview()
    const frame = host.frames.at(-1)
    expect(frame?.roots[0]?.selectable).toBe(true)
    expect(findNativeText(frame, 'First paragraph')?.selectable).toBeNull()
    expect(findNativeText(frame, 'Second paragraph')?.selectable).toBeNull()
  })

  it('allows preview selection to be disabled', async () => {
    const host = await mountPreview(false)
    expect(host.frames.at(-1)?.roots[0]?.selectable).toBe(false)
  })

  it('reuses unchanged blocks across a middle insertion', async () => {
    const initial: MdNode[] = Array.from({ length: 336 }, (_, index) => ({
      kind: 'paragraph',
      signature: `block-${index}`,
      children: [{ kind: 'text', text: `Paragraph ${index}` }],
    }))
    const { host, update } = await mountDocumentPreview(initial)
    const beforeIDs = host.frames.at(-1)!.roots[0]!.children.map((child) => child.id)
    const fullRenders = host.frames.length - host.patches.length

    await update([
      ...initial.slice(0, 54),
      { kind: 'heading', signature: 'new', children: [{ kind: 'text', text: 'New heading' }] },
      ...initial.slice(54),
    ])

    const after = host.frames.at(-1)!.roots[0]!
    const afterIDs = after.children.map((child) => child.id)
    expect(host.frames.length - host.patches.length).toBe(fullRenders)
    expect(afterIDs.slice(0, 54)).toEqual(beforeIDs.slice(0, 54))
    expect(afterIDs.slice(55)).toEqual(beforeIDs.slice(54))
    expect(after.children[54]?.text).toBe('New heading')
    expect(host.patches.at(-1)?.upserts).toHaveLength(2)
  })

  it('keeps sibling blocks stable when a paragraph becomes a heading', async () => {
    const initial: MdNode[] = ['A', 'B', 'C'].map((text) => ({
      kind: 'paragraph', signature: text.toLowerCase(), children: [{ kind: 'text', text }],
    }))
    const { host, update } = await mountDocumentPreview(initial)
    const beforeIDs = host.frames.at(-1)!.roots[0]!.children.map((child) => child.id)
    const fullRenders = host.frames.length - host.patches.length

    await update([
      initial[0]!,
      { kind: 'heading', level: 2, signature: 'b-heading', children: [{ kind: 'text', text: 'B' }] },
      initial[2]!,
    ])

    expect(host.frames.length - host.patches.length).toBe(fullRenders)
    const after = host.frames.at(-1)!.roots[0]!
    expect(after.children[0]?.id).toBe(beforeIDs[0])
    expect(after.children[2]?.id).toBe(beforeIDs[2])
    expect(after.children[1]?.style).toMatchObject({ fontSize: 24, fontWeight: 700 })
  })

  it('keeps repeated identical blocks stable with unique keys', async () => {
    const repeated = (): MdNode => ({
      kind: 'paragraph', signature: 'same', children: [{ kind: 'text', text: 'Repeated' }],
    })
    const { host, update } = await mountDocumentPreview([repeated(), repeated()])
    const beforeIDs = host.frames.at(-1)!.roots[0]!.children.map((child) => child.id)
    const fullRenders = host.frames.length - host.patches.length

    await update([
      { kind: 'heading', signature: 'new', children: [{ kind: 'text', text: 'New heading' }] },
      repeated(),
      repeated(),
    ])

    expect(host.frames.length - host.patches.length).toBe(fullRenders)
    const afterIDs = host.frames.at(-1)!.roots[0]!.children.map((child) => child.id)
    expect(afterIDs.slice(1)).toEqual(beforeIDs)
  })
})

describe('inlineContent', () => {
  it('keeps plain runs out of the following styled span', () => {
    const node: MdNode = {
      kind: 'paragraph',
      children: [
        { kind: 'text', text: 'Some ' },
        { kind: 'emphasis', level: 2, children: [{ kind: 'text', text: 'bold' }] },
        { kind: 'text', text: ', ' },
        { kind: 'emphasis', level: 1, children: [{ kind: 'text', text: 'italic' }] },
        { kind: 'text', text: ', and ' },
        { kind: 'codeSpan', children: [{ kind: 'text', text: 'inline code' }] },
        { kind: 'text', text: ' in one paragraph.' },
      ],
    }
    expect(runs(node)).toEqual([
      { text: 'Some ' },
      { text: 'bold', weight: 700 },
      { text: ', ' },
      { text: 'italic', italic: true },
      { text: ', and ' },
      { text: 'inline code', family: 'monospace', background: '#eff0f1', backgroundRadius: 6, paddingX: 4 },
      { text: ' in one paragraph.' },
    ])
  })

  it('styles link text without the surrounding prose', () => {
    const node: MdNode = {
      kind: 'paragraph',
      children: [
        { kind: 'text', text: 'see ' },
        { kind: 'link', url: 'https://example.com', children: [{ kind: 'text', text: 'docs' }] },
        { kind: 'text', text: '.' },
      ],
    }
    expect(runs(node)).toEqual([
      { text: 'see ' },
      { text: 'docs', color: '#0969da', url: 'https://example.com' },
      { text: '.' },
    ])
  })

  it('marks strikethrough runs for GFM ~~strike~~ nodes', () => {
    const node: MdNode = {
      kind: 'paragraph',
      children: [
        { kind: 'text', text: 'keep ' },
        { kind: 'strikethrough', children: [{ kind: 'text', text: 'gone' }] },
        { kind: 'text', text: ' text' },
      ],
    }
    expect(runs(node)).toEqual([
      { text: 'keep ' },
      { text: 'gone', strikethrough: true },
      { text: ' text' },
    ])
  })

  it('nests emphasis inside code and links', () => {
    const node: MdNode = {
      kind: 'paragraph',
      children: [
        {
          kind: 'link',
          url: 'https://example.com',
          children: [
            { kind: 'text', text: 'a ' },
            { kind: 'emphasis', level: 2, children: [{ kind: 'text', text: 'b' }] },
          ],
        },
        { kind: 'text', text: ' ' },
        { kind: 'codeSpan', children: [{ kind: 'text', text: 'c' }] },
      ],
    }
    expect(runs(node)).toEqual([
      { text: 'a ', color: '#0969da', url: 'https://example.com' },
      { text: 'b', weight: 700, color: '#0969da', url: 'https://example.com' },
      { text: ' ' },
      { text: 'c', family: 'monospace', background: '#eff0f1', backgroundRadius: 6, paddingX: 4 },
    ])
  })
})
