import { describe, expect, it } from 'vitest'
import type { HostElement, NativeFrameInput, NativeNode, Style } from '@vuedraw/renderer-interface'
import {
  applyNativeTreePatch,
  countNativeNodes,
  createNativeSerializationCache,
  diffNativeFrame,
  markNativeSerializationDirty,
  serializeNativeFrame,
  shouldFallbackToFullTree,
} from '../src/native'

function node(
  id: number,
  type: string,
  fields: Partial<Omit<NativeNode, 'id' | 'type' | 'children'>> & { children?: NativeNode[] } = {},
): NativeNode {
  const {
    children = [],
    src = '',
    canvas = '',
    text = '',
    value = '',
    placeholder = '',
    spans = '',
    cursor = 0,
    selectionStart = 0,
    selectionEnd = 0,
    selectable = null,
    accessibility,
    scrollTop = 0,
    style = {},
    layout = false,
    rangeItemHeight = 0,
    rangeOverscan = 0,
    drag,
    attach,
  } = fields
  return {
    id,
    type,
    src,
    canvas,
    text,
    value,
    placeholder,
    spans,
    cursor,
    selectionStart,
    selectionEnd,
    selectable,
    accessibility,
    scrollTop,
    style,
    layout,
    rangeItemHeight,
    rangeOverscan,
    drag,
    attach,
    children,
  }
}

function frame(roots: NativeNode[], focusedId = 0): NativeFrameInput {
  return { roots, focusedId }
}

function host(id: number, type: string, props: Record<string, unknown> = {}, children: HostElement[] = []): HostElement {
  const element: HostElement = { id, kind: 'element', type, props, children, parent: null }
  for (const child of children) child.parent = element
  return element
}

describe('serializeNativeFrame', () => {
  it('preserves aggregate text order with cached children', () => {
    const nested = host(2, 'text')
    nested.children = [{ kind: 'text', text: 'world', parent: nested }]
    const tree = host(1, 'view', {}, [nested])
    tree.children.unshift({ kind: 'text', text: 'hello ', parent: tree })
    tree.children.push({ kind: 'comment', text: 'ignored', parent: tree })
    const root = host(0, 'root', {}, [tree])
    const cache = createNativeSerializationCache()
    const elements = new Map<number, HostElement>()
    expect(serializeNativeFrame(root, null, null, elements, cache).roots[0]?.text).toBe('hello world')
    expect(serializeNativeFrame(root, null, null, elements, cache).roots[0]?.text).toBe('hello world')
  })

  it('reuses clean subtrees and rebuilds only dirty paths', () => {
    const left = host(2, 'input', { value: 'A' })
    const right = host(3, 'input', { value: 'B' })
    const tree = host(1, 'view', {}, [left, right])
    const root = host(0, 'root', {}, [tree])
    const cache = createNativeSerializationCache()
    const elements = new Map<number, HostElement>()
    const first = serializeNativeFrame(root, null, null, elements, cache)
    const second = serializeNativeFrame(root, null, null, elements, cache)
    expect(second.roots[0]).toBe(first.roots[0])

    left.props.value = 'changed'
    markNativeSerializationDirty(cache, left)
    const third = serializeNativeFrame(root, null, null, elements, cache)
    expect(third.roots[0]).not.toBe(second.roots[0])
    expect(third.roots[0]!.children[0]).not.toBe(second.roots[0]!.children[0])
    expect(third.roots[0]!.children[1]).toBe(second.roots[0]!.children[1])
    expect(diffNativeFrame(second, third)?.upserts).toEqual([
      expect.objectContaining({ id: 2, value: 'changed' }),
    ])
  })
})

describe('diffNativeFrame', () => {
  it('returns null when frames are identical', () => {
    const previous = frame([node(1, 'text', { text: 'Hi' })])
    const next = frame([node(1, 'text', { text: 'Hi' })])
    expect(diffNativeFrame(previous, next)).toBeNull()
  })

  it('upserts text changes', () => {
    const previous = frame([node(1, 'view', { children: [node(2, 'text', { text: 'A' })] })])
    const next = frame([node(1, 'view', { children: [node(2, 'text', { text: 'B' })] })])
    expect(diffNativeFrame(previous, next)).toEqual({
      focusedId: 0,
      upserts: [expect.objectContaining({ id: 2, text: 'B' })],
      children: {},
      removes: [],
    })
  })

  it('upserts accessibility changes', () => {
    const previous = frame([node(1, 'button', {
      text: 'Save', accessibility: { role: 'button', label: 'Save' },
    })])
    const next = frame([node(1, 'button', {
      text: 'Save', accessibility: { role: 'button', label: 'Save document' },
    })])
    expect(diffNativeFrame(previous, next)?.upserts).toEqual([
      expect.objectContaining({
        id: 1,
        accessibility: expect.objectContaining({ label: 'Save document' }),
      }),
    ])
  })

  it('upserts style changes', () => {
    const styleA: Style = { color: '#111' }
    const styleB: Style = { color: '#222' }
    const previous = frame([node(1, 'text', { text: 'Hi', style: styleA })])
    const next = frame([node(1, 'text', { text: 'Hi', style: styleB })])
    expect(diffNativeFrame(previous, next)?.upserts).toEqual([
      expect.objectContaining({ id: 1, style: styleB }),
    ])
  })

  it('emits children reorders without upserts when fields match', () => {
    const a = node(2, 'text', { text: 'A' })
    const b = node(3, 'text', { text: 'B' })
    const previous = frame([node(1, 'view', { children: [a, b] })])
    const next = frame([node(1, 'view', { children: [
      node(3, 'text', { text: 'B' }),
      node(2, 'text', { text: 'A' }),
    ] })])
    expect(diffNativeFrame(previous, next)).toEqual({
      focusedId: 0,
      upserts: [],
      children: { '1': [3, 2] },
      removes: [],
    })
  })

  it('removes deleted subtrees and rebinds parents', () => {
    const previous = frame([node(1, 'view', {
      children: [node(2, 'text', { text: 'Keep' }), node(3, 'text', { text: 'Gone' })],
    })])
    const next = frame([node(1, 'view', { children: [node(2, 'text', { text: 'Keep' })] })])
    expect(diffNativeFrame(previous, next)).toEqual({
      focusedId: 0,
      upserts: [],
      children: { '1': [2] },
      removes: [3],
    })
  })

  it('removes every node in a deleted subtree', () => {
    const previous = frame([node(1, 'view', {
      children: [node(2, 'view', { children: [node(3, 'text', { text: 'Gone' })] })],
    })])
    const next = frame([node(1, 'view')])
    expect(diffNativeFrame(previous, next)).toEqual({
      focusedId: 0,
      upserts: [],
      children: { '1': [] },
      removes: [2, 3],
    })
  })

  it('patches focus-only changes', () => {
    const previous = frame([node(1, 'input', { value: 'x' })], 0)
    const next = frame([node(1, 'input', { value: 'x' })], 1)
    expect(diffNativeFrame(previous, next)).toEqual({
      focusedId: 1,
      upserts: [],
      children: {},
      removes: [],
    })
  })

  it('patches focus-visible changes independently of focus', () => {
    const previous = frame([node(1, 'button', { text: 'Save' })], 1)
    const next = frame([node(1, 'button', { text: 'Save' })], 1)
    next.focusVisibleId = 1
    const patch = diffNativeFrame(previous, next)
    expect(patch).toEqual({
      focusedId: 1,
      focusVisibleId: 1,
      upserts: [],
      children: {},
      removes: [],
    })
    expect(applyNativeTreePatch(previous, patch!)).toEqual(next)
  })

  it('upserts new nodes and root children', () => {
    const previous = frame([node(1, 'text', { text: 'A' })])
    const next = frame([
      node(1, 'text', { text: 'A' }),
      node(2, 'text', { text: 'B' }),
    ])
    expect(diffNativeFrame(previous, next)).toEqual({
      focusedId: 0,
      upserts: [expect.objectContaining({ id: 2, text: 'B' })],
      children: { '0': [1, 2] },
      removes: [],
    })
  })
})

describe('applyNativeTreePatch', () => {
  it('materializes diffs back into an equivalent frame', () => {
    const previous = frame([node(1, 'view', {
      children: [node(2, 'text', { text: 'A' }), node(3, 'text', { text: 'B' })],
    })], 0)
    const next = frame([node(1, 'view', {
      children: [node(3, 'text', { text: 'B!' }), node(4, 'text', { text: 'C' })],
    })], 4)
    const patch = diffNativeFrame(previous, next)
    expect(patch).not.toBeNull()
    expect(applyNativeTreePatch(previous, patch!)).toEqual(next)
  })

  it('updates child fields in place when only upserts are sent', () => {
    const previous = frame([node(1, 'view', {
      children: [node(2, 'text', { text: '0' }), node(3, 'text', { text: '+1' })],
    })])
    const next = frame([node(1, 'view', {
      children: [node(2, 'text', { text: '1' }), node(3, 'text', { text: '+1' })],
    })])
    const patch = diffNativeFrame(previous, next)
    expect(patch).not.toBeNull()
    expect(patch!.children).toEqual({})
    expect(applyNativeTreePatch(previous, patch!)).toEqual(next)
  })
})

describe('shouldFallbackToFullTree', () => {
  it('falls back when more than half the nodes change', () => {
    expect(shouldFallbackToFullTree({
      focusedId: 0,
      upserts: [{ id: 1 } as never, { id: 2 } as never],
      children: {},
      removes: [],
    }, 3)).toBe(true)
  })

  it('keeps patches for small localized updates', () => {
    expect(shouldFallbackToFullTree({
      focusedId: 0,
      upserts: [{ id: 1 } as never],
      children: {},
      removes: [],
    }, 10)).toBe(false)
  })
})

describe('countNativeNodes', () => {
  it('counts nested nodes', () => {
    expect(countNativeNodes(frame([
      node(1, 'view', { children: [node(2, 'text', { text: 'A' }), node(3, 'text', { text: 'B' })] }),
    ]))).toBe(3)
  })
})
