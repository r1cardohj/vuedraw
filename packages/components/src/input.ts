import { defineComponent, h, ref, watch } from '@vue/runtime-core'
import type { HostKeyEvent, HostPointerEvent } from '@vuedraw/renderer-interface'

function previousCharacterOffset(value: string, offset: number): number {
  if (offset >= 2) {
    const low = value.charCodeAt(offset - 1)
    const high = value.charCodeAt(offset - 2)
    if (low >= 0xdc00 && low <= 0xdfff && high >= 0xd800 && high <= 0xdbff) return offset - 2
  }
  return Math.max(0, offset - 1)
}

function nextCharacterOffset(value: string, offset: number): number {
  if (offset + 1 < value.length) {
    const high = value.charCodeAt(offset)
    const low = value.charCodeAt(offset + 1)
    if (high >= 0xd800 && high <= 0xdbff && low >= 0xdc00 && low <= 0xdfff) return offset + 2
  }
  return Math.min(value.length, offset + 1)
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
    const value = ref(props.modelValue)
    const cursor = ref(value.value.length)
    const selectionAnchor = ref<number | null>(null)

    watch(() => props.modelValue, (nextValue) => {
      if (nextValue === value.value) return
      value.value = nextValue
      cursor.value = nextValue.length
      selectionAnchor.value = null
    })

    function selectionStart(): number {
      return selectionAnchor.value === null ? cursor.value : Math.min(selectionAnchor.value, cursor.value)
    }

    function selectionEnd(): number {
      return selectionAnchor.value === null ? cursor.value : Math.max(selectionAnchor.value, cursor.value)
    }

    function update(nextValue: string, nextCursor: number): void {
      value.value = nextValue
      cursor.value = nextCursor
      selectionAnchor.value = null
      emit('update:modelValue', nextValue)
      emit('input', nextValue)
    }

    function removeSelection(): boolean {
      const start = selectionStart()
      const end = selectionEnd()
      if (start === end) return false
      update(value.value.slice(0, start) + value.value.slice(end), start)
      return true
    }

    function moveCursor(nextCursor: number, extendSelection: boolean): void {
      if (extendSelection && selectionAnchor.value === null) selectionAnchor.value = cursor.value
      if (!extendSelection) selectionAnchor.value = null
      cursor.value = nextCursor
    }

    function insertText(text: string): void {
      if (/[\u0000-\u001f\u007f]/.test(text)) return
      const start = selectionStart()
      const end = selectionEnd()
      update(value.value.slice(0, start) + text + value.value.slice(end), start + text.length)
    }

    let pointerDragging = false
    let pointerDragUnit = 1
    let pointerDragStart: [number, number] = [0, 0]

    function pointerDown(event: HostPointerEvent): void {
      if (event.textOffset === undefined) return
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
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'a') {
        selectionAnchor.value = 0
        cursor.value = value.value.length
        return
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
