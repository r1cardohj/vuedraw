import { defineComponent, h } from '@vue/runtime-core'

export const CheckBox = defineComponent({
  name: 'CheckBox',
  inheritAttrs: false,
  props: {
    checked: { type: Boolean, default: false },
    disabled: { type: Boolean, default: false },
    size: { type: Number, default: 16 },
  },
  emits: ['update:checked', 'change'],
  setup(props, { attrs, emit }) {
    function toggle(): void {
      if (props.disabled) return
      emit('update:checked', !props.checked)
      emit('change', !props.checked)
    }
    return () => {
      const size = props.size
      const radius = Math.max(2, Math.round(size / 4))
      const box = {
        width: size,
        height: size,
        borderRadius: radius,
        flexShrink: 0,
        justifyContent: 'center',
        alignItems: 'center',
        backgroundColor: props.checked ? '#007aff' : '#d0d7de',
        padding: props.checked ? 0 : 1,
      }
      const fill = props.checked
        ? [h('text', { selectable: false, style: { color: '#ffffff', fontSize: size * 0.75, fontWeight: 700 } }, '✓')]
        : [h('view', { style: { width: '100%', height: '100%', backgroundColor: '#ffffff', borderRadius: radius - 1 } })]
      const style = typeof attrs.style === 'object' && attrs.style !== null && !Array.isArray(attrs.style)
        ? { ...box, ...(attrs.style as Record<string, unknown>) }
        : box
      const click = (event: unknown): void => {
        if (props.disabled) return
        ;(attrs.onClick as ((e: unknown) => void) | undefined)?.(event)
        toggle()
      }
      return h('view', { ...attrs, style, onClick: click }, fill)
    }
  },
})
