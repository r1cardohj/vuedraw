import { defineComponent, h, ref, watch } from '@vue/runtime-core'
import type { HostElement, HostKeyEvent, HostPointerEvent, LayoutEvent } from '@vuedraw/renderer-interface'
import { nextCharacterOffset, previousCharacterOffset, wordRange } from './editing'

interface TextareaBridge {
  textareaNavigate?: (
    value: string, cursor: number, action: string, goalX: number,
    width: number, fontSize: number, fontWeight: number, lineHeight: number,
  ) => string
}

interface Navigation {
  cursor: number
  goalX: number
}

/** UTF-16 code-unit offsets into `modelValue` (same as host `selectionStart`/`End`). */
export interface TextAreaSelection {
  start: number
  end: number
}

/** Imperative API for toolbars (wrap/insert) and document loads via component ref. */
export interface TextAreaExpose {
  getSelection(): TextAreaSelection
  setSelection(start: number, end?: number): void
  setCursor(offset: number): void
  /** Atomically replace the document and caret/selection (records one undo step). */
  setValueAndSelection(nextValue: string, start: number, end?: number): void
  /**
   * Replace the whole document and clear undo/redo (open file / reload).
   * Prefer this over assigning `modelValue` when the prior edit history must not survive.
   * Default caret is at the start of the new document.
   */
  replaceDocument(nextValue: string, start?: number, end?: number): void
  /** Focus the textarea (e.g. after a toolbar command). */
  focus(): void
}

// Without the native bridge, goalX counts UTF-16 columns instead of DIPs.
function fallbackNavigate(value: string, cursor: number, action: string, goalX: number): Navigation {
  const lines = value.split('\n')
  const before = value.slice(0, cursor)
  const line = (before.match(/\n/g) ?? []).length
  const start = before.lastIndexOf('\n') + 1
  const col = cursor - start
  const lineStart = (index: number): number => {
    let offset = 0
    for (let i = 0; i < index; i += 1) offset += lines[i]!.length + 1
    return offset
  }
  switch (action) {
    case 'up':
    case 'down': {
      const target = Math.max(0, Math.min(lines.length - 1, line + (action === 'up' ? -1 : 1)))
      const goal = goalX >= 0 ? goalX : col
      return { cursor: lineStart(target) + Math.min(goal, lines[target]!.length), goalX: goal }
    }
    case 'lineStart':
      return { cursor: start, goalX: -1 }
    case 'lineEnd':
      return { cursor: start + lines[line]!.length, goalX: -1 }
    case 'docStart':
      return { cursor: 0, goalX: -1 }
    case 'docEnd':
      return { cursor: value.length, goalX: -1 }
  }
  return { cursor, goalX: -1 }
}

export const TextArea = defineComponent({
  name: 'TextArea',
  inheritAttrs: false,
  props: {
    modelValue: { type: String, default: '' },
    placeholder: { type: String, default: '' },
    /** Soft-tab width in spaces for Tab / Shift-Tab indent (markdown-friendly default: 2). */
    tabSize: { type: Number, default: 2 },
  },
  emits: ['update:modelValue', 'input'],
  setup(props, { attrs, emit, expose }) {
    interface HistorySnapshot {
      value: string
      cursor: number
      selectionAnchor: number | null
    }

    const disabled = () => attrs.disabled === true || attrs.disabled === ''
    const element = ref<HostElement | null>(null)
    const value = ref(props.modelValue)
    const cursor = ref(value.value.length)
    const selectionAnchor = ref<number | null>(null)
    const goalX = ref(-1)
    const contentWidth = ref(0)
    const undoStack: HistorySnapshot[] = []
    const redoStack: HistorySnapshot[] = []
    let coalesceTyping = false
    let lastEdit = 0

    function styleNumber(name: string, fallback: number): number {
      const style = attrs.style as Record<string, unknown> | undefined
      const raw = style?.[name]
      return typeof raw === 'number' ? raw : fallback
    }

    function layout(event: LayoutEvent): void {
      const left = styleNumber('paddingLeft', styleNumber('padding', 0))
      const right = styleNumber('paddingRight', styleNumber('padding', 0))
      contentWidth.value = Math.max(0, event.width - left - right)
    }

    function navigate(action: string): Navigation {
      const native = (globalThis as { __vuedrawNative?: TextareaBridge }).__vuedrawNative
      if (typeof native?.textareaNavigate === 'function' && contentWidth.value > 0) {
        return JSON.parse(native.textareaNavigate(
          value.value, cursor.value, action, goalX.value,
          contentWidth.value, styleNumber('fontSize', 16), styleNumber('fontWeight', 400), styleNumber('lineHeight', 0),
        )) as Navigation
      }
      return fallbackNavigate(value.value, cursor.value, action, goalX.value)
    }

    function selectionStart(): number {
      return selectionAnchor.value === null ? cursor.value : Math.min(selectionAnchor.value, cursor.value)
    }

    function selectionEnd(): number {
      return selectionAnchor.value === null ? cursor.value : Math.max(selectionAnchor.value, cursor.value)
    }

    function clampOffset(offset: number, length = value.value.length): number {
      if (!Number.isFinite(offset)) return 0
      return Math.max(0, Math.min(Math.trunc(offset), length))
    }

    function applySelection(start: number, end: number, length = value.value.length): void {
      const a = clampOffset(start, length)
      const b = clampOffset(end, length)
      coalesceTyping = false
      goalX.value = -1
      if (a === b) {
        selectionAnchor.value = null
        cursor.value = a
        return
      }
      selectionAnchor.value = a
      cursor.value = b
    }

    /**
     * Soft sync when the parent writes `modelValue` (toolbar transform via v-model, etc.).
     * Clamps caret/selection, records one undo step, and does not wipe history.
     * Use `replaceDocument` for open/reload when prior undo must be discarded.
     */
    function applyExternalPatch(nextValue: string): void {
      recordHistory(false)
      const length = nextValue.length
      const nextCursor = clampOffset(cursor.value, length)
      const nextAnchor = selectionAnchor.value === null
        ? null
        : clampOffset(selectionAnchor.value, length)
      value.value = nextValue
      cursor.value = nextCursor
      selectionAnchor.value = nextAnchor !== null && nextAnchor !== nextCursor ? nextAnchor : null
      goalX.value = -1
      coalesceTyping = false
    }

    watch(() => props.modelValue, (nextValue) => {
      if (nextValue === value.value) return
      applyExternalPatch(nextValue)
    })

    function getSelection(): TextAreaSelection {
      return { start: selectionStart(), end: selectionEnd() }
    }

    function setSelection(start: number, end: number = start): void {
      applySelection(start, end)
    }

    function setCursor(offset: number): void {
      applySelection(offset, offset)
    }

    function setValueAndSelection(nextValue: string, start: number, end: number = start): void {
      const length = nextValue.length
      const a = clampOffset(start, length)
      const b = clampOffset(end, length)
      recordHistory(false)
      goalX.value = -1
      publish({
        value: nextValue,
        cursor: b,
        selectionAnchor: a === b ? null : a,
      })
    }

    function replaceDocument(nextValue: string, start = 0, end: number = start): void {
      const length = nextValue.length
      const a = clampOffset(start, length)
      const b = clampOffset(end, length)
      undoStack.length = 0
      redoStack.length = 0
      coalesceTyping = false
      goalX.value = -1
      publish({
        value: nextValue,
        cursor: b,
        selectionAnchor: a === b ? null : a,
      })
    }

    expose({
      getSelection,
      setSelection,
      setCursor,
      setValueAndSelection,
      replaceDocument,
      focus: () => element.value?.focus?.(),
    } satisfies TextAreaExpose)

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
      goalX.value = -1
      publish({ value: nextValue, cursor: nextCursor, selectionAnchor: null })
    }

    function undo(): void {
      const previous = undoStack.pop()
      if (!previous) return
      redoStack.push(snapshot())
      coalesceTyping = false
      goalX.value = -1
      publish(previous)
    }

    function redo(): void {
      const next = redoStack.pop()
      if (!next) return
      undoStack.push(snapshot())
      coalesceTyping = false
      goalX.value = -1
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
      if (disabled() || /[\u0000-\u0009\u000b-\u001f\u007f]/.test(text)) return
      const start = selectionStart()
      const end = selectionEnd()
      const typing = start === end && text !== '\n' && Array.from(text).length === 1
      update(value.value.slice(0, start) + text + value.value.slice(end), start + text.length, typing)
    }

    function resolvedTabSize(): number {
      const raw = props.tabSize
      if (!Number.isFinite(raw)) return 2
      return Math.max(1, Math.min(Math.trunc(raw), 16))
    }

    /**
     * Tab / Shift-Tab for editor-class TextArea:
     * - Tab with a collapsed caret inserts a soft tab (spaces)
     * - Tab with a selection indents every line the selection touches
     * - Shift-Tab unindents those lines (or the current line when collapsed)
     * Handling Tab here also keeps focus in the TextArea (keydown is consumed).
     */
    function indentSelection(unindent: boolean): void {
      const text = value.value
      const start = selectionStart()
      const end = selectionEnd()
      const size = resolvedTabSize()
      const pad = ' '.repeat(size)

      if (!unindent && start === end) {
        update(text.slice(0, start) + pad + text.slice(end), start + size)
        return
      }

      const blockStart = text.lastIndexOf('\n', start - 1) + 1
      let blockEnd = end
      if (start !== end && end > 0 && text[end - 1] === '\n') {
        blockEnd = end - 1
      } else {
        const nl = text.indexOf('\n', end)
        blockEnd = nl < 0 ? text.length : nl
      }
      if (blockEnd < blockStart) blockEnd = blockStart

      let result = text.slice(0, blockStart)
      let pos = blockStart
      let nextStart = start
      let nextEnd = end
      let accumulated = 0

      while (pos <= blockEnd) {
        const nl = text.indexOf('\n', pos)
        const lineEnd = nl < 0 || nl > blockEnd ? blockEnd : nl
        const line = text.slice(pos, lineEnd)

        let remove = 0
        if (unindent) {
          if (line.startsWith('\t')) remove = 1
          else {
            while (remove < size && remove < line.length && line[remove] === ' ') remove += 1
          }
        }
        const delta = unindent ? -remove : size
        const replacement = unindent ? line.slice(remove) : pad + line

        // Recompute endpoints after each edited line so multi-line indents accumulate.
        if (start >= pos) {
          nextStart = unindent && start < pos + remove
            ? pos + accumulated
            : start + accumulated + delta
        }
        if (end >= pos) {
          nextEnd = unindent && end < pos + remove
            ? pos + accumulated
            : end + accumulated + delta
        }

        accumulated += delta
        result += replacement
        if (nl < 0 || nl >= blockEnd) {
          result += text.slice(lineEnd)
          break
        }
        result += '\n'
        pos = nl + 1
      }

      if (result === text) return
      if (nextEnd < nextStart) nextEnd = nextStart
      recordHistory(false)
      goalX.value = -1
      publish({
        value: result,
        cursor: nextEnd,
        selectionAnchor: nextStart === nextEnd ? null : nextStart,
      })
    }

    let pointerDragging = false
    let pointerDragUnit = 1
    let pointerDragStart: [number, number] = [0, 0]

    function pointerDown(event: HostPointerEvent): void {
      if (disabled() || event.textOffset === undefined) return
      coalesceTyping = false
      goalX.value = -1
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
      if (disabled()) return
      const offset = cursor.value
      if (event.ctrlKey || event.metaKey) {
        switch (event.key.toLowerCase()) {
          case 'a':
            coalesceTyping = false
            goalX.value = -1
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
          goalX.value = -1
          if (!event.shiftKey && selectionStart() !== selectionEnd()) moveCursor(selectionStart(), false)
          else moveCursor(previousCharacterOffset(value.value, offset), event.shiftKey)
          return
        case 'ArrowRight':
          goalX.value = -1
          if (!event.shiftKey && selectionStart() !== selectionEnd()) moveCursor(selectionEnd(), false)
          else moveCursor(nextCharacterOffset(value.value, offset), event.shiftKey)
          return
        case 'ArrowUp':
        case 'ArrowDown': {
          const result = navigate(event.key === 'ArrowUp' ? 'up' : 'down')
          goalX.value = result.goalX
          moveCursor(result.cursor, event.shiftKey)
          return
        }
        case 'Home': {
          goalX.value = -1
          moveCursor(navigate(event.ctrlKey || event.metaKey ? 'docStart' : 'lineStart').cursor, event.shiftKey)
          return
        }
        case 'End': {
          goalX.value = -1
          moveCursor(navigate(event.ctrlKey || event.metaKey ? 'docEnd' : 'lineEnd').cursor, event.shiftKey)
          return
        }
        case 'Enter':
          insertText('\n')
          return
        case 'Tab':
          indentSelection(event.shiftKey)
          return
      }
    }

    function nativeValue(nextValue: string): void {
      if (!disabled()) update(nextValue, nextValue.length)
    }

    function nativeSelection(selection: { start: number; end: number }): void {
      if (disabled()) return
      coalesceTyping = false
      goalX.value = -1
      const offset = (raw: number) => Number.isFinite(raw) ? Math.max(0, Math.min(value.value.length, Math.trunc(raw))) : 0
      selectionAnchor.value = offset(selection.start)
      cursor.value = offset(selection.end)
    }

    return () => h('textarea', {
      ...attrs,
      ref: element,
      value: value.value,
      placeholder: props.placeholder,
      cursor: cursor.value,
      selectionStart: selectionStart(),
      selectionEnd: selectionEnd(),
      onTextinput: insertText,
      onNativeValue: [attrs.onNativeValue, nativeValue],
      onNativeSelection: [attrs.onNativeSelection, nativeSelection],
      onKeydown: [attrs.onKeydown, keyDown],
      onPointerdown: [attrs.onPointerdown, pointerDown],
      onPointermove: [attrs.onPointermove, pointerMove],
      onPointerup: [attrs.onPointerup, pointerUp],
      onLayout: [attrs.onLayout, layout],
    })
  },
})
