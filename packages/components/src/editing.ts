interface GraphemeBridge {
  graphemeBoundaries?: (value: string) => string
}

let graphemeCacheValue: string | null = null
let graphemeCache: number[] = []

export function graphemeOffsets(value: string): number[] {
  if (value === graphemeCacheValue) return graphemeCache
  const native = (globalThis as { __vuedrawNative?: GraphemeBridge }).__vuedrawNative
  let offsets: number[]
  if (typeof native?.graphemeBoundaries === 'function') {
    offsets = JSON.parse(native.graphemeBoundaries(value)) as number[]
  } else if (typeof Intl !== 'undefined' && typeof Intl.Segmenter === 'function') {
    offsets = []
    for (const part of new Intl.Segmenter(undefined, { granularity: 'grapheme' }).segment(value)) {
      offsets.push(part.index)
    }
    offsets.push(value.length)
  } else {
    offsets = []
    for (let i = 0; i < value.length;) {
      offsets.push(i)
      const high = value.charCodeAt(i)
      i += high >= 0xd800 && high <= 0xdbff && i + 1 < value.length ? 2 : 1
    }
    offsets.push(value.length)
  }
  graphemeCacheValue = value
  graphemeCache = offsets
  return offsets
}

export function previousCharacterOffset(value: string, offset: number): number {
  let previous = 0
  for (const boundary of graphemeOffsets(value)) {
    if (boundary >= offset) return previous
    previous = boundary
  }
  return previous
}

export function nextCharacterOffset(value: string, offset: number): number {
  for (const boundary of graphemeOffsets(value)) {
    if (boundary > offset) return boundary
  }
  return value.length
}

function characterCategory(character: string): number {
  if (/[\p{L}\p{N}\p{M}_]/u.test(character)) return 1
  if (/\s/u.test(character)) return 2
  return 3
}

export function wordRange(value: string, offset: number): [number, number] {
  if (value.length === 0) return [0, 0]
  let start = Math.min(offset, value.length)
  if (start === value.length) start = previousCharacterOffset(value, start)
  const category = characterCategory(value.slice(start, nextCharacterOffset(value, start)))
  let end = nextCharacterOffset(value, start)
  while (start > 0) {
    const previousStart = previousCharacterOffset(value, start)
    const previous = value.slice(previousStart, start)
    if (characterCategory(previous) !== category) break
    start = previousStart
  }
  while (end < value.length) {
    const next = nextCharacterOffset(value, end)
    if (characterCategory(value.slice(end, next)) !== category) break
    end = next
  }
  return [start, end]
}
