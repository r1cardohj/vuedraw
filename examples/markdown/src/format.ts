export interface TextSelection {
  start: number
  end: number
}

export interface FormatResult {
  text: string
  selection: TextSelection
}

interface LineEdit {
  remove: number
  add: number
}

interface Block {
  start: number
  end: number
  lineStart: number
  lineEnd: number
  lines: string[]
}

function blockOf(text: string, selection: TextSelection): Block {
  const start = Math.max(0, Math.min(selection.start, text.length))
  const end = Math.max(start, Math.min(selection.end, text.length))
  const lineStart = start > 0 ? text.lastIndexOf('\n', start - 1) + 1 : 0
  // A selection ending right after a newline should not pull in the next line.
  const probe = end > start && end > 0 && text[end - 1] === '\n' ? end - 1 : end
  const newline = text.indexOf('\n', probe)
  const lineEnd = newline < 0 ? text.length : newline
  return { start, end, lineStart, lineEnd, lines: text.slice(lineStart, lineEnd).split('\n') }
}

/** Applies per-line prefix edits and maps the selection through them. */
function applyLineEdits(text: string, block: Block, nextLines: string[], edits: LineEdit[]): FormatResult {
  const original = text.slice(block.lineStart, block.lineEnd)
  const nextBlock = nextLines.join('\n')
  if (nextBlock === original) {
    return { text, selection: { start: block.start, end: block.end } }
  }
  const next = text.slice(0, block.lineStart) + nextBlock + text.slice(block.lineEnd)
  const map = (position: number): number => {
    const relative = position - block.lineStart
    let shift = 0
    let lineStart = 0
    for (let index = 0; index < block.lines.length; index += 1) {
      const lineEnd = lineStart + block.lines[index]!.length
      const edit = edits[index]!
      if (relative <= lineEnd) {
        const inside = relative - lineStart
        // A caret at or inside a stripped prefix lands after the new prefix
        // (or at the line start when the prefix is removed).
        const nextInside = edit.remove > 0 && inside <= edit.remove
          ? edit.add
          : Math.max(0, Math.min(nextLines[index]!.length, inside - edit.remove + edit.add))
        return block.lineStart + lineStart + shift + nextInside
      }
      shift += edit.add - edit.remove
      lineStart = lineEnd + 1
    }
    return next.length
  }
  return { text: next, selection: { start: map(block.start), end: map(block.end) } }
}

/** Wraps or unwraps the selection with an inline marker such as `**` or `` ` ``. */
export function wrapSelection(text: string, selection: TextSelection, marker: string): FormatResult {
  const start = Math.max(0, Math.min(selection.start, text.length))
  const end = Math.max(start, Math.min(selection.end, text.length))
  if (start === end) {
    const inside = text.slice(Math.max(0, start - marker.length), start) === marker
      && text.slice(start, start + marker.length) === marker
    if (inside) {
      const next = text.slice(0, start - marker.length) + text.slice(start + marker.length)
      return { text: next, selection: { start: start - marker.length, end: start - marker.length } }
    }
    const next = text.slice(0, start) + marker + marker + text.slice(end)
    return { text: next, selection: { start: start + marker.length, end: start + marker.length } }
  }
  const before = text.slice(Math.max(0, start - marker.length), start)
  const after = text.slice(end, end + marker.length)
  if (before === marker && after === marker) {
    const next = text.slice(0, start - marker.length) + text.slice(start, end) + text.slice(end + marker.length)
    return { text: next, selection: { start: start - marker.length, end: end - marker.length } }
  }
  const next = text.slice(0, start) + marker + text.slice(start, end) + marker + text.slice(end)
  return { text: next, selection: { start: start + marker.length, end: end + marker.length } }
}

/** Toggles a line prefix, removing it from every selected line when all have it. */
export function togglePrefix(
  text: string,
  selection: TextSelection,
  prefix: string,
  pattern: RegExp,
): FormatResult {
  const block = blockOf(text, selection)
  const off = block.lines.every((line) => pattern.test(line))
  const nextLines: string[] = []
  const edits: LineEdit[] = []
  for (const line of block.lines) {
    const match = line.match(pattern)
    const remove = match ? match[0].length : 0
    const add = off ? '' : prefix
    nextLines.push(add + line.slice(remove))
    edits.push({ remove, add: add.length })
  }
  return applyLineEdits(text, block, nextLines, edits)
}

/** Applies the given heading level, stripping any other heading level first. */
export function toggleHeading(text: string, selection: TextSelection, target = '## '): FormatResult {
  const block = blockOf(text, selection)
  const anyHeading = /^#{1,6} /
  const off = block.lines.every((line) => line.startsWith(target))
  const nextLines: string[] = []
  const edits: LineEdit[] = []
  for (const line of block.lines) {
    const match = line.match(anyHeading)
    const remove = match ? match[0].length : 0
    const add = off ? '' : target
    nextLines.push(add + line.slice(remove))
    edits.push({ remove, add: add.length })
  }
  return applyLineEdits(text, block, nextLines, edits)
}

/** Toggles a numbered list; added lines are numbered from 1. */
export function toggleNumberedList(text: string, selection: TextSelection): FormatResult {
  const block = blockOf(text, selection)
  const pattern = /^\d+\.\s/
  const off = block.lines.every((line) => pattern.test(line))
  const nextLines: string[] = []
  const edits: LineEdit[] = []
  block.lines.forEach((line, index) => {
    const match = line.match(pattern)
    const remove = match ? match[0].length : 0
    const add = off ? '' : `${index + 1}. `
    nextLines.push(add + line.slice(remove))
    edits.push({ remove, add: add.length })
  })
  return applyLineEdits(text, block, nextLines, edits)
}

/** Inserts `[label](url)`, selecting the url placeholder; selects `text` when empty. */
export function insertLink(text: string, selection: TextSelection): FormatResult {
  const start = Math.max(0, Math.min(selection.start, text.length))
  const end = Math.max(start, Math.min(selection.end, text.length))
  if (start === end) {
    const snippet = '[text](url)'
    return {
      text: text.slice(0, start) + snippet + text.slice(end),
      selection: { start: start + 1, end: start + 5 },
    }
  }
  const label = text.slice(start, end)
  const snippet = `[${label}](url)`
  const urlStart = start + label.length + 3
  return {
    text: text.slice(0, start) + snippet + text.slice(end),
    selection: { start: urlStart, end: urlStart + 3 },
  }
}
