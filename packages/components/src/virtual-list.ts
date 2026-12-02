import { defineComponent, h, ref, type PropType, type SlotsType } from '@vue/runtime-core'
import type { LayoutEvent } from '@vuedraw/renderer-interface'
import { ScrollView } from './scroll-view'

export const VirtualList = defineComponent({
  name: 'VirtualList',
  inheritAttrs: false,
  props: {
    items: { type: Array as PropType<unknown[]>, required: true },
    itemHeight: { type: Number, required: true },
    overscan: { type: Number, default: 2 },
    itemKey: { type: Function as PropType<(item: any, index: number) => string | number>, default: undefined },
  },
  slots: Object as SlotsType<{
    default: { item: any, index: number }
    empty: Record<never, never>
  }>,
  setup(props, { attrs, slots }) {
    const viewportHeight = ref(0)

    function layout(event: LayoutEvent): void {
      if (viewportHeight.value !== event.height) viewportHeight.value = event.height
    }

    return () => h(ScrollView, {
      ...attrs,
      onLayout: [attrs.onLayout, layout],
    }, {
      default: ({ scrollTop }: { scrollTop: number }) => {
        if (props.items.length === 0) return slots.empty?.({})
        const itemHeight = Math.max(1, props.itemHeight)
        const overscan = Math.max(0, Math.floor(props.overscan))
        const start = Math.max(0, Math.floor(scrollTop / itemHeight) - overscan)
        const end = Math.min(
          props.items.length,
          Math.ceil((scrollTop + viewportHeight.value) / itemHeight) + overscan,
        )
        const children = []
        if (start > 0) {
          children.push(h('view', {
            key: '$start',
            style: { width: '100%', height: start * itemHeight, flexShrink: 0 },
          }))
        }
        for (let index = start; index < end; index += 1) {
          const item = props.items[index]
          children.push(h('view', {
            key: props.itemKey?.(item, index) ?? index,
            style: { width: '100%', height: itemHeight, flexShrink: 0 },
          }, slots.default?.({ item, index })))
        }
        if (end < props.items.length) {
          children.push(h('view', {
            key: '$end',
            style: { width: '100%', height: (props.items.length - end) * itemHeight, flexShrink: 0 },
          }))
        }
        return children
      },
    })
  },
})
