import { defineComponent, h } from '@vue/runtime-core'
import { glass } from './glass'

export const Switch = defineComponent({
  name: 'Switch',
  props: {
    modelValue: { type: Boolean, required: true },
    disabled: { type: Boolean, default: false },
  },
  emits: ['update:modelValue'],
  setup(props, { emit }) {
    return () => {
      const on = props.modelValue
      return h('view', {
        style: {
          width: 52,
          height: 32,
          borderRadius: 16,
          backgroundColor: on ? glass.blue : glass.track,
          transition: 'background-color 200ms ease-out',
          justifyContent: 'center',
          opacity: props.disabled ? 0.4 : 1,
        },
        onClick: () => {
          if (!props.disabled) emit('update:modelValue', !on)
        },
      }, [
        h('view', {
          style: {
            width: 28,
            height: 28,
            margin: 2,
            transform: on ? 'translate(20px, 0px)' : 'translate(0px, 0px)',
            transition: 'transform 200ms cubic-bezier(0.2, 0, 0, 1)',
          },
        }, [
          h('view', {
            style: {
              position: 'absolute',
              left: -2,
              top: 2,
              width: 32,
              height: 32,
              borderRadius: 16,
              backgroundColor: glass.shadow,
            },
          }),
          h('view', {
            style: { position: 'absolute', left: 0, top: 0, width: 28, height: 28, borderRadius: 14, backgroundColor: glass.knob },
          }),
        ]),
      ])
    }
  },
})