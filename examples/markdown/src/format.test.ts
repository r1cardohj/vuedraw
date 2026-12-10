import { describe, expect, it } from 'vitest'
import {
  insertLink,
  toggleHeading,
  toggleNumberedList,
  togglePrefix,
  wrapSelection,
} from './format'

describe('markdown formatting commands', () => {
  it('wraps and unwraps inline markers', () => {
    expect(wrapSelection('hello', { start: 0, end: 5 }, '**')).toEqual({
      text: '**hello**',
      selection: { start: 2, end: 7 },
    })
    expect(wrapSelection('**hello**', { start: 2, end: 7 }, '**')).toEqual({
      text: 'hello',
      selection: { start: 0, end: 5 },
    })
  })

  it('inserts empty markers at a collapsed caret and toggles them off', () => {
    expect(wrapSelection('ab', { start: 1, end: 1 }, '**')).toEqual({
      text: 'a****b',
      selection: { start: 3, end: 3 },
    })
    expect(wrapSelection('****', { start: 2, end: 2 }, '**')).toEqual({
      text: '',
      selection: { start: 0, end: 0 },
    })
  })

  it('adds and removes a prefix on every selected line', () => {
    expect(togglePrefix('a\nb', { start: 0, end: 3 }, '- ', /^- /)).toEqual({
      text: '- a\n- b',
      selection: { start: 2, end: 7 },
    })
    expect(togglePrefix('- a\n- b', { start: 0, end: 7 }, '- ', /^- /)).toEqual({
      text: 'a\nb',
      selection: { start: 0, end: 3 },
    })
  })

  it('does not prefix the line after a trailing newline', () => {
    expect(togglePrefix('a\n', { start: 0, end: 2 }, '- ', /^- /)).toEqual({
      text: '- a\n',
      selection: { start: 2, end: 4 },
    })
  })

  it('switches heading levels and toggles them off', () => {
    expect(toggleHeading('Title', { start: 0, end: 5 })).toEqual({
      text: '## Title',
      selection: { start: 3, end: 8 },
    })
    expect(toggleHeading('# Title', { start: 0, end: 7 })).toEqual({
      text: '## Title',
      selection: { start: 3, end: 8 },
    })
    expect(toggleHeading('## Title', { start: 0, end: 8 })).toEqual({
      text: 'Title',
      selection: { start: 0, end: 5 },
    })
  })

  it('numbers list items and removes the numbering', () => {
    expect(toggleNumberedList('a\nb', { start: 0, end: 3 })).toEqual({
      text: '1. a\n2. b',
      selection: { start: 3, end: 9 },
    })
    expect(toggleNumberedList('1. a\n2. b', { start: 3, end: 9 })).toEqual({
      text: 'a\nb',
      selection: { start: 0, end: 3 },
    })
  })

  it('inserts a link and selects the url placeholder', () => {
    expect(insertLink('label', { start: 0, end: 5 })).toEqual({
      text: '[label](url)',
      selection: { start: 8, end: 11 },
    })
    expect(insertLink('', { start: 0, end: 0 })).toEqual({
      text: '[text](url)',
      selection: { start: 1, end: 5 },
    })
  })
})
