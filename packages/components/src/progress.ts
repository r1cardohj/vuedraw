import { defineComponent, h } from '@vue/runtime-core'
import { glass } from './glass'

export const Progress = defineComponent({
  name: 'Progress',
  props: {
    value: { type: Number, default: 0 },
    indeterminate: { type: Boolean, default: false },
  },
  setup(props) {
    return () => {
      const fraction = Math.min(1, Math.max(0, props.value))
      return h('view', {
        style: {
          width: '100%',
          height: 6,
          borderRadius: 3,
          backgroundColor: glass.track,
          overflowY: 'hidden',
        },
      }, [
        h('view', {
          style: {
            width: props.indeterminate ? '30%' : `${fraction * 100}%`,
            height: 6,
            borderRadius: 3,
            backgroundColor: glass.blue,
            indeterminate: props.indeterminate,
            transition: props.indeterminate ? undefined : 'width 200ms ease-out',
          },
        }),
      ])
    }
  },
})