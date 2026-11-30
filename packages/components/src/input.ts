import { defineComponent, h, ref, watch } from '@vue/runtime-core'
import type { HostKeyEvent } from '@vuedraw/renderer-interface'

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

    watch(() => props.modelValue, (nextValue) => {
      if (nextValue === value.value) return
      value.value = nextValue
      cursor.value = nextValue.length
    })

    function update(nextValue: string, nextCursor: number): void {
      value.value = nextValue
      cursor.value = nextCursor
      emit('update:modelValue', nextValue)
      emit('input', nextValue)
    }

    function insertText(text: string): void {
      if (/[\u0000-\u001f\u007f]/.test(text)) return
      const offset = cursor.value
      update(value.value.slice(0, offset) + text + value.value.slice(offset), offset + text.length)
    }

    function keyDown(event: HostKeyEvent): void {
      const offset = cursor.value
      switch (event.key) {
        case 'Backspace': {
          if (offset === 0) return
          const start = previousCharacterOffset(value.value, offset)
          update(value.value.slice(0, start) + value.value.slice(offset), start)
          return
        }
        case 'Delete': {
          if (offset >= value.value.length) return
          const end = nextCharacterOffset(value.value, offset)
          update(value.value.slice(0, offset) + value.value.slice(end), offset)
          return
        }
        case 'ArrowLeft':
          cursor.value = previousCharacterOffset(value.value, offset)
          return
        case 'ArrowRight':
          cursor.value = nextCharacterOffset(value.value, offset)
          return
        case 'Home':
          cursor.value = 0
          return
        case 'End':
          cursor.value = value.value.length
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
      onTextinput: insertText,
      onKeydown: [attrs.onKeydown, keyDown],
    })
  },
})
