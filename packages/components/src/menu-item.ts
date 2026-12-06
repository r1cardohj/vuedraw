import { defineComponent, h, ref, watch, type PropType, type VNode } from '@vue/runtime-core'
import { usePointer } from '@vuedraw/core'
import { glass } from './glass'
import { containsRect, type Rect } from './popper'

export const MenuItem = defineComponent({
  name: 'VueDrawMenuItem',
  props: {
    label: { type: String, default: '' },
    disabled: { type: Boolean, default: false },
    selected: { type: Boolean, default: false },
    height: { type: Number, default: 30 },
  },
  emits: {
    select: () => true,
  },
  setup(props, { emit, slots }) {
    const rect = ref<Rect | null>(null)
    const pointer = usePointer()
    const hovered = ref(false)
    watch([pointer, rect], () => {
      const box = rect.value
      hovered.value = box !== null && !props.disabled && containsRect(box, pointer.value.x, pointer.value.y)
    })
    return (): VNode => h('view', {
      style: {
        flexDirection: 'row',
        alignItems: 'center',
        gap: 6,
        height: props.height,
        flexShrink: 0,
        borderRadius: 10,
        paddingLeft: 8,
        paddingRight: 10,
        backgroundColor: hovered.value ? glass.blue : '#00000000',
      },
      onLayout: (event: { x: number; y: number; width: number; height: number }) => {
        rect.value = { x: event.x, y: event.y, width: event.width, height: event.height }
      },
      onClick: () => {
        if (!props.disabled) emit('select')
      },
    }, [
      h('text', {
        style: { width: 14, fontSize: 12, fontWeight: 700, color: hovered.value ? '#FFFFFF' : glass.blue, opacity: props.selected ? 1 : 0 },
      }, '✓'),
      h('text', {
        style: { flexGrow: 1, fontSize: 13, color: props.disabled ? glass.muted : hovered.value ? '#FFFFFF' : glass.label },
      }, props.label),
      slots.default?.(),
    ])
  },
})