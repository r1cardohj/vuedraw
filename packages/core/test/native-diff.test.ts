import { describe, expect, it } from 'vitest'
import type { NativeFrameInput, NativeNode, Style } from '@vuedraw/renderer-interface'
import {
  applyNativeTreePatch,
  countNativeNodes,
  diffNativeFrame,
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
    selectable = false,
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
