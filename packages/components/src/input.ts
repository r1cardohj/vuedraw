import { defineComponent, h, ref, watch } from '@vue/runtime-core'
import type { HostKeyEvent, HostPointerEvent } from '@vuedraw/renderer-interface'

interface GraphemeBridge {
  graphemeBoundaries?: (value: string) => string
}

let graphemeCacheValue: string | null = null
let graphemeCache: number[] = []

function graphemeOffsets(value: string): number[] {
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

function previousCharacterOffset(value: string, offset: number): number {
  let previous = 0
  for (const boundary of graphemeOffsets(value)) {
    if (boundary >= offset) return previous
    previous = boundary
  }
  return previous
}

function nextCharacterOffset(value: string, offset: number): number {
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

function wordRange(value: string, offset: number): [number, number] {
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

export const Input = defineComponent({
  name: 'Input',
  inheritAttrs: false,
  props: {
    modelValue: { type: String, default: '' },
    placeholder: { type: String, default: '' },
  },
  emits: ['update:modelValue', 'input', 'enter'],
  setup(props, { attrs, emit }) {
    interface HistorySnapshot {
      value: string
      cursor: number
      selectionAnchor: number | null
    }

    const value = ref(props.modelValue)
    const cursor = ref(value.value.length)
    const selectionAnchor = ref<number | null>(null)
    const undoStack: HistorySnapshot[] = []
    const redoStack: HistorySnapshot[] = []
    let coalesceTyping = false
    let lastEdit = 0

    watch(() => props.modelValue, (nextValue) => {
      if (nextValue === value.value) return
      value.value = nextValue
      cursor.value = nextValue.length
      selectionAnchor.value = null
      undoStack.length = 0
      redoStack.length = 0
      coalesceTyping = false
    })

    function selectionStart(): number {
      return selectionAnchor.value === null ? cursor.value : Math.min(selectionAnchor.value, cursor.value)
    }

    function selectionEnd(): number {
      return selectionAnchor.value === null ? cursor.value : Math.max(selectionAnchor.value, cursor.value)
    }

    function snapshot(): HistorySnapshot {
      return { value: value.value, cursor: cursor.value, selectionAnchor: selectionAnchor.value }
    }

    function recordHistory(coalesce: boolean): void {
      const now = Date.now()
      if (coalesce && coalesceTyping && now - lastEdit < 1000 && undoStack.length > 0) {
        lastEdit = now
        return
      }
      undoStack.push(snapshot())
      if (undoStack.length > 200) undoStack.shift()
      redoStack.length = 0
      coalesceTyping = coalesce
      lastEdit = now
    }

    function publish(snapshot: HistorySnapshot): void {
      value.value = snapshot.value
      cursor.value = snapshot.cursor
      selectionAnchor.value = snapshot.selectionAnchor
      emit('update:modelValue', snapshot.value)
      emit('input', snapshot.value)
    }

    function update(nextValue: string, nextCursor: number, coalesce = false): void {
      recordHistory(coalesce)
      publish({ value: nextValue, cursor: nextCursor, selectionAnchor: null })
    }

    function undo(): void {
      const previous = undoStack.pop()
      if (!previous) return
      redoStack.push(snapshot())
      coalesceTyping = false
      publish(previous)
    }

    function redo(): void {
      const next = redoStack.pop()
      if (!next) return
      undoStack.push(snapshot())
      coalesceTyping = false
      publish(next)
    }

    function removeSelection(): boolean {
      const start = selectionStart()
      const end = selectionEnd()
      if (start === end) return false
      update(value.value.slice(0, start) + value.value.slice(end), start)
      return true
    }

    function moveCursor(nextCursor: number, extendSelection: boolean): void {
      coalesceTyping = false
      if (extendSelection && selectionAnchor.value === null) selectionAnchor.value = cursor.value
      if (!extendSelection) selectionAnchor.value = null
      cursor.value = nextCursor
    }

    function insertText(text: string): void {
      if (/[\u0000-\u001f\u007f]/.test(text)) return
      const start = selectionStart()
      const end = selectionEnd()
      const typing = start === end && Array.from(text).length === 1
      update(value.value.slice(0, start) + text + value.value.slice(end), start + text.length, typing)
    }

    let pointerDragging = false
    let pointerDragUnit = 1
    let pointerDragStart: [number, number] = [0, 0]

    function pointerDown(event: HostPointerEvent): void {
      if (event.textOffset === undefined) return
      coalesceTyping = false
      pointerDragging = true
      pointerDragUnit = Math.min(event.clickCount ?? 1, 3)
      if (pointerDragUnit === 1) {
        selectionAnchor.value = event.textOffset
        cursor.value = event.textOffset
      } else if (pointerDragUnit === 2) {
        const [start, end] = wordRange(value.value, event.textOffset)
        selectionAnchor.value = start
        cursor.value = end
      } else {
        selectionAnchor.value = 0
        cursor.value = value.value.length
      }
      pointerDragStart = [selectionAnchor.value, cursor.value]
    }

    function pointerMove(event: HostPointerEvent): void {
      if (!pointerDragging || event.textOffset === undefined) return
      if (pointerDragUnit === 1) {
        cursor.value = event.textOffset
      } else if (pointerDragUnit === 2) {
        const [start, end] = wordRange(value.value, event.textOffset)
        if (event.textOffset < pointerDragStart[0]) {
          selectionAnchor.value = pointerDragStart[1]
          cursor.value = start
        } else {
          selectionAnchor.value = pointerDragStart[0]
          cursor.value = Math.max(end, pointerDragStart[1])
        }
      }
    }

    function pointerUp(): void {
      pointerDragging = false
    }

    function keyDown(event: HostKeyEvent): void {
      const offset = cursor.value
      if (event.ctrlKey || event.metaKey) {
        switch (event.key.toLowerCase()) {
          case 'a':
            coalesceTyping = false
            selectionAnchor.value = 0
            cursor.value = value.value.length
            return
          case 'z':
            if (event.shiftKey) redo()
            else undo()
            return
          case 'y':
            redo()
            return
        }
      }
      switch (event.key) {
        case 'Backspace': {
          if (removeSelection()) return
          if (offset === 0) return
          const start = previousCharacterOffset(value.value, offset)
          update(value.value.slice(0, start) + value.value.slice(offset), start)
          return
        }
        case 'Delete': {
          if (removeSelection()) return
          if (offset >= value.value.length) return
          const end = nextCharacterOffset(value.value, offset)
          update(value.value.slice(0, offset) + value.value.slice(end), offset)
          return
        }
        case 'ArrowLeft':
          if (!event.shiftKey && selectionStart() !== selectionEnd()) moveCursor(selectionStart(), false)
          else moveCursor(previousCharacterOffset(value.value, offset), event.shiftKey)
          return
        case 'ArrowRight':
          if (!event.shiftKey && selectionStart() !== selectionEnd()) moveCursor(selectionEnd(), false)
          else moveCursor(nextCharacterOffset(value.value, offset), event.shiftKey)
          return
        case 'Home':
          moveCursor(0, event.shiftKey)
          return
        case 'End':
          moveCursor(value.value.length, event.shiftKey)
          return
        case 'Enter':
          coalesceTyping = false
          emit('enter', value.value)
      }
    }

    return () => h('input', {
      ...attrs,
      value: value.value,
      placeholder: props.placeholder,
      cursor: cursor.value,
      selectionStart: selectionStart(),
      selectionEnd: selectionEnd(),
      onTextinput: insertText,
      onKeydown: [attrs.onKeydown, keyDown],
      onPointerdown: [attrs.onPointerdown, pointerDown],
      onPointermove: [attrs.onPointermove, pointerMove],
      onPointerup: [attrs.onPointerup, pointerUp],
    })
  },
})
