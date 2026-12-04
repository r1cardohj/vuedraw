import { describe, expect, it } from 'vitest'
import { inlineContent, type MdNode } from '../src/markdown'

function runs(node: MdNode): { text: string; weight?: number; italic?: boolean; family?: string; color?: string }[] {
  const { text, spans } = inlineContent(node)
  const runes = Array.from(text)
  const out: { text: string; weight?: number; italic?: boolean; family?: string; color?: string }[] = []
  let from = 0
  for (const span of spans) {
    const { end, ...style } = span
    out.push({ text: runes.slice(from, end).join(''), ...style })
    from = end
  }
  expect(from).toBe(runes.length)
  return out
}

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
      { text: 'inline code', family: 'monospace' },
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
      { text: 'docs', color: '#0969da' },
      { text: '.' },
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
      { text: 'a ', color: '#0969da' },
      { text: 'b', weight: 700, color: '#0969da' },
      { text: ' ' },
      { text: 'c', family: 'monospace' },
    ])
  })
})
