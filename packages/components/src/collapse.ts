import { defineComponent, h } from '@vue/runtime-core'
import { ref } from '@vuedraw/core'
import type { LayoutEvent, Style } from '@vuedraw/renderer-interface'

export const Collapse = defineComponent({
  name: 'Collapse',
  props: {
    open: { type: Boolean, required: true },
    duration: { type: Number, default: 250 },
    ease: { type: String, default: 'ease-out' },
    delay: { type: Number, default: 0 },
  },
  emits: ['opened', 'closed'],
  setup(props, { slots, emit }) {
    const measured = ref<number | null>(null)
    const onLayout = (event: LayoutEvent) => {
      measured.value = event.height
    }
    return () => {
      const height = measured.value === null
        ? (props.open ? undefined : 0)
        : (props.open ? measured.value : 0)
      const style: Style = {
        height,
        opacity: props.open ? 1 : 0,
        overflowY: 'hidden',
        flexShrink: 0,
        transition: `height ${props.duration}ms ${props.ease} ${props.delay}ms, opacity ${props.duration}ms ${props.ease} ${props.delay}ms`,
      }
      return h('view', {
        style,
        onTransitionEnd: () => emit(props.open ? 'opened' : 'closed'),
      }, [
        h('view', { style: { flexShrink: 0 }, onLayout }, slots.default?.()),
      ])
    }
  },
})