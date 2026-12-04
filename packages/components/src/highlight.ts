export interface HighlightSpan {
  end: number
  family?: string
  color?: string
}

const KEYWORDS = new Set([
  'break', 'case', 'chan', 'const', 'continue', 'default', 'defer', 'else',
  'fallthrough', 'for', 'func', 'go', 'goto', 'if', 'import', 'interface',
  'map', 'package', 'range', 'return', 'select', 'struct', 'switch', 'type',
  'var',
])
const CONSTANTS = new Set(['nil', 'true', 'false', 'iota'])
const TYPES = new Set([
  'any', 'bool', 'byte', 'complex64', 'complex128', 'error', 'float32',
  'float64', 'int', 'int8', 'int16', 'int32', 'int64', 'rune', 'string',
  'uint', 'uint8', 'uint16', 'uint32', 'uint64', 'uintptr',
])

const RED = '#cf222e'
const PURPLE = '#8250df'
const BLUE = '#0550ae'
const STRING = '#0a3069'
const COMMENT = '#6e7781'

const OPERATORS = '&*+-=<>!%|^?:/'
const PUNCTUATION = '.,;()[]{}'

function isWordChar(c: string): boolean {
  return /[\p{L}\p{N}_]/u.test(c)
}

export function highlightSpans(code: string, language: string): HighlightSpan[] {
  const runes = Array.from(code)
  const at = (i: number): string => runes[i] ?? ''
  const spans: HighlightSpan[] = []
  const push = (end: number, color?: string): void => {
    spans.push(color ? { end, family: 'monospace', color } : { end, family: 'monospace' })
  }
  if (language !== 'go') {
    if (runes.length > 0) push(runes.length)
    return spans
  }
  let i = 0
  let prevKind = ''
  const nextSignificant = (from: number): string => {
    while (from < runes.length && /\s/.test(at(from))) from++
    return at(from)
  }
  while (i < runes.length) {
    const c = at(i)
    if (/\s/.test(c)) {
      while (i < runes.length && /\s/.test(at(i))) i++
      push(i)
      continue
    }
    if (c === '/' && at(i + 1) === '/') {
      while (i < runes.length && at(i) !== '\n') i++
      push(i, COMMENT)
      prevKind = ''
      continue
    }
    if (c === '/' && at(i + 1) === '*') {
      i += 2
      while (i < runes.length && !(at(i) === '*' && at(i + 1) === '/')) i++
      i = Math.min(runes.length, i + 2)
      push(i, COMMENT)
      prevKind = ''
      continue
    }
    if (c === '"' || c === '\'' || c === '`') {
      const quote = c
      i++
      while (i < runes.length && at(i) !== quote) {
        if (at(i) === '\\' && quote !== '`') i++
        i++
      }
      i = Math.min(runes.length, i + 1)
      push(i, STRING)
      prevKind = 'value'
      continue
    }
    if (/[0-9]/.test(c)) {
      while (i < runes.length && /[0-9a-fA-FxXoObB._]/.test(at(i))) i++
      push(i, BLUE)
      prevKind = 'value'
      continue
    }
    if (isWordChar(c)) {
      const start = i
      while (i < runes.length && isWordChar(at(i))) i++
      const word = runes.slice(start, i).join('')
      let color: string | undefined
      if (nextSignificant(i) === '(') color = PURPLE
      else if (prevKind === 'dot') color = BLUE
      else if (prevKind === 'amp') color = RED
      else if (KEYWORDS.has(word) || CONSTANTS.has(word)) color = RED
      else if (TYPES.has(word)) color = BLUE
      push(i, color)
      prevKind = 'value'
      continue
    }
    if (OPERATORS.includes(c)) {
      const start = i
      while (i < runes.length && OPERATORS.includes(at(i))) i++
      const op = runes.slice(start, i).join('')
      push(i, RED)
      prevKind = op.includes('&') ? 'amp' : 'op'
      continue
    }
    if (PUNCTUATION.includes(c)) {
      i++
      push(i)
      prevKind = c === '.' ? 'dot' : 'punct'
      continue
    }
    i++
    push(i)
    prevKind = ''
  }
  return spans
}
