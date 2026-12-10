import { afterEach, describe, expect, it } from 'vitest'
import { defineComponent, h, nextTick, ref } from '@vue/runtime-core'
import { createApp } from '@vuedraw/core'
import { findNativeText, nativeText, TestHost } from '../../core/test/helpers'
import { inlineContent, Markdown, MARKDOWN_WINDOW_THRESHOLD, type MdNode } from '../src/markdown'

const original = globalThis.__vuedrawNative

afterEach(() => {
  globalThis.__vuedrawNative = original
})

async function flush(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
  await nextTick()
}

/** Layout a content-tall Markdown/VirtualList root against an ancestor clip. */
function layoutContentTall(
  host: TestHost,
  viewportHeight = 800,
  contentScroll = 0,
  contentHeight = 80_000,
): void {
  const root = host.frames.at(-1)?.roots[0]
  expect(root).toBeDefined()
  host.layout(root!.id, {
    x: 0,
    y: -contentScroll,
    width: 400,
    height: contentHeight,
    scrollTop: 0,
    maxScrollY: 0,
    clipTop: 0,
    clipHeight: viewportHeight,
  })
}

function previewRows(host: TestHost) {
  const root = host.frames.at(-1)!.roots[0]!
  // Flat: children are blocks. Content-tall windowed: row wrappers (+ spacers).
  return root.children.filter((child) => nativeText({ roots: [child], focusedId: 0 }).length > 0)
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
  async function mountPreview(selectable?: boolean): Promise<{ host: TestHost, unmount: () => void }> {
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
        return () => h(Markdown, {
          source: 'preview',
          debounceMs: 0,
          ...(selectable === undefined ? {} : { selectable }),
        })
      },
    }), host)
    app.mount()
    await flush()
    return { host, unmount: () => app.unmount() }
  }

  async function mountDocumentPreview(
    initial: MdNode[],
    options: { debounceMs?: number, windowing?: boolean } = {},
  ): Promise<{
    host: TestHost
    update(blocks: MdNode[]): Promise<void>
    unmount: () => void
  }> {
    const source = ref('initial')
    let current = initial
    const windowing = options.windowing
    const shouldLayout = windowing === true && initial.length >= MARKDOWN_WINDOW_THRESHOLD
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
      setup: () => () => h(Markdown, {
        source: source.value,
        debounceMs: options.debounceMs ?? 0,
        ...(windowing === undefined ? {} : { windowing }),
      }),
    }), host)
    app.mount()
    await flush()
    if (shouldLayout) {
      layoutContentTall(host)
      await flush()
    }
    return {
      host,
      unmount: () => app.unmount(),
      async update(next: MdNode[]): Promise<void> {
        current = next
        source.value += '\n'
        await flush()
        await flush()
        if (windowing === true && next.length >= MARKDOWN_WINDOW_THRESHOLD) {
          layoutContentTall(host)
          await flush()
        }
      },
    }
  }

  it('uses one selectable scope for all preview paragraphs by default', async () => {
    const { host, unmount } = await mountPreview()
    const frame = host.frames.at(-1)
    expect(frame?.roots[0]?.type).toBe('view')
    expect(frame?.roots[0]?.selectable).toBe(true)
    expect(findNativeText(frame, 'First paragraph')?.selectable).toBeNull()
    expect(findNativeText(frame, 'Second paragraph')?.selectable).toBeNull()
    unmount()
  })

  it('allows preview selection to be disabled', async () => {
    const { host, unmount } = await mountPreview(false)
    expect(host.frames.at(-1)?.roots[0]?.selectable).toBe(false)
    unmount()
  })

  it('keeps the default short-doc tree master-shaped (flat view + gap, no ScrollView)', async () => {
    const initial: MdNode[] = Array.from({ length: 3 }, (_, index) => ({
      kind: 'paragraph',
      signature: `short-${index}`,
      children: [{ kind: 'text', text: `Short ${index}` }],
    }))
    const { host, unmount } = await mountDocumentPreview(initial)
    const root = host.frames.at(-1)!.roots[0]!
    expect(root.type).toBe('view')
    expect(root.style).toMatchObject({ gap: 12 })
    expect(root.children).toHaveLength(3)
    expect(nativeText(host.frames.at(-1))).toEqual(['Short 0', 'Short 1', 'Short 2'])
    unmount()
  })

  it('keeps large docs flat when windowing is disabled', async () => {
    const initial: MdNode[] = Array.from({ length: MARKDOWN_WINDOW_THRESHOLD + 10 }, (_, index) => ({
      kind: 'paragraph',
      signature: `block-${index}`,
      children: [{ kind: 'text', text: `Paragraph ${index}` }],
    }))
    const { host, unmount } = await mountDocumentPreview(initial, { windowing: false })
    const root = host.frames.at(-1)!.roots[0]!
    expect(root.type).toBe('view')
    expect(root.children).toHaveLength(initial.length)
    unmount()
  })

  it('windows long previews as a content-tall view when enabled (parent ScrollView scrolls)', async () => {
    const initial: MdNode[] = Array.from({ length: Math.max(200, MARKDOWN_WINDOW_THRESHOLD + 10) }, (_, index) => ({
      kind: 'paragraph',
      signature: `block-${index}`,
      children: [{ kind: 'text', text: `Paragraph ${index}` }],
    }))
    const { host, unmount } = await mountDocumentPreview(initial, { windowing: true })
    layoutContentTall(host, 120, 0)
    await flush()
    const texts = nativeText(host.frames.at(-1))
    expect(texts).toContain('Paragraph 0')
    expect(texts).not.toContain(`Paragraph ${initial.length - 1}`)
    expect(texts.filter((text) => text.startsWith('Paragraph ')).length).toBeLessThan(40)
    // mygo-style: still a view (not owning ScrollView), with spacers + visible rows.
    expect(host.frames.at(-1)!.roots[0]!.type).toBe('view')
    expect(host.frames.at(-1)!.roots[0]!.children.length).toBeGreaterThan(1)
    expect(host.frames.at(-1)!.roots[0]!.children.length).toBeLessThan(initial.length)

    layoutContentTall(host, 120, 3_600)
    await flush()
    const scrolled = nativeText(host.frames.at(-1))
    expect(scrolled.some((text) => /^Paragraph \d+$/.test(text))).toBe(true)
    expect(scrolled).not.toContain('Paragraph 0')
    unmount()
  })

  it('honors debounceMs before invoking markdown.parse', async () => {
    const parses: string[] = []
    const source = ref('one')
    globalThis.__vuedrawNative = {
      async invoke(method, value) {
        if (method === 'markdown.parse') {
          const body = JSON.parse(String(value)) as { source: string }
          parses.push(body.source)
          return JSON.stringify({
            kind: 'document',
            children: [{ kind: 'paragraph', children: [{ kind: 'text', text: body.source }] }],
          })
        }
        return '{}'
      },
    } as typeof globalThis.__vuedrawNative
    const host = new TestHost()
    const app = createApp(defineComponent({
      setup: () => () => h(Markdown, { source: source.value, debounceMs: 40 }),
    }), host)
    app.mount()
    await nextTick()
    expect(parses).toEqual([])

    await new Promise<void>((resolve) => { setTimeout(resolve, 60) })
    await nextTick()
    expect(parses).toEqual(['one'])

    source.value = 'two'
    await nextTick()
    source.value = 'three'
    await new Promise<void>((resolve) => { setTimeout(resolve, 20) })
    await nextTick()
    expect(parses).toEqual(['one'])
    await new Promise<void>((resolve) => { setTimeout(resolve, 50) })
    await nextTick()
    expect(parses).toEqual(['one', 'three'])
    app.unmount()
  })

  it('reuses unchanged blocks across a middle insertion', async () => {
    const initial: MdNode[] = Array.from({ length: 336 }, (_, index) => ({
      kind: 'paragraph',
      signature: `block-${index}`,
      children: [{ kind: 'text', text: `Paragraph ${index}` }],
    }))
    // Flat tree so every block id is comparable (#44 signature reuse).
    const { host, update, unmount } = await mountDocumentPreview(initial, { windowing: false })
    const beforeIDs = previewRows(host).map((child) => child.id)

    await update([
      ...initial.slice(0, 54),
      { kind: 'heading', signature: 'new', children: [{ kind: 'text', text: 'New heading' }] },
      ...initial.slice(54),
    ])

    const afterRows = previewRows(host)
    const afterIDs = afterRows.map((child) => child.id)
    expect(afterIDs.slice(0, 54)).toEqual(beforeIDs.slice(0, 54))
    expect(afterIDs.slice(55)).toEqual(beforeIDs.slice(54))
    expect(nativeText({ roots: [afterRows[54]!], focusedId: 0 })).toContain('New heading')
    expect(host.patches.at(-1)?.upserts.length).toBeLessThan(10)
    unmount()
  })

  it('keeps sibling blocks stable when a paragraph becomes a heading', async () => {
    const initial: MdNode[] = ['A', 'B', 'C'].map((text) => ({
      kind: 'paragraph', signature: text.toLowerCase(), children: [{ kind: 'text', text }],
    }))
    const { host, update, unmount } = await mountDocumentPreview(initial)
    const beforeIDs = previewRows(host).map((child) => child.id)

    await update([
      initial[0]!,
      { kind: 'heading', level: 2, signature: 'b-heading', children: [{ kind: 'text', text: 'B' }] },
      initial[2]!,
    ])

    const afterRows = previewRows(host)
    expect(afterRows[0]?.id).toBe(beforeIDs[0])
    expect(afterRows[2]?.id).toBe(beforeIDs[2])
    expect(afterRows[1]?.style).toMatchObject({ fontSize: 24, fontWeight: 700 })
    unmount()
  })

  it('keeps repeated identical blocks stable with unique keys', async () => {
    const repeated = (): MdNode => ({
      kind: 'paragraph', signature: 'same', children: [{ kind: 'text', text: 'Repeated' }],
    })
    const { host, update, unmount } = await mountDocumentPreview([repeated(), repeated()])
    const beforeIDs = previewRows(host).map((child) => child.id)

    await update([
      { kind: 'heading', signature: 'new', children: [{ kind: 'text', text: 'New heading' }] },
      repeated(),
      repeated(),
    ])

    const afterIDs = previewRows(host).map((child) => child.id)
    expect(afterIDs.slice(1)).toEqual(beforeIDs)
    unmount()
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
