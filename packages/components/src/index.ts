import { defineComponent, h, type Plugin } from '@vue/runtime-core'
import { Input } from './input'

export { Input } from './input'

export const View = defineComponent({
  name: 'View',
  inheritAttrs: false,
  setup(_, { attrs, slots }) {
    return () => h('view', attrs, slots.default?.())
  },
})

export const Text = defineComponent({
  name: 'Text',
  inheritAttrs: false,
  setup(_, { attrs, slots }) {
    return () => h('text', attrs, slots.default?.())
  },
})

export const Button = defineComponent({
  name: 'Button',
  inheritAttrs: false,
  emits: ['click'],
  setup(_, { attrs, emit, slots }) {
    return () => h('button', {
      ...attrs,
      onClick: (event: unknown) => emit('click', event),
    }, slots.default?.())
  },
})

export const VuedrawComponents: Plugin = {
  install(app) {
    app.component('View', View)
    app.component('Text', Text)
    app.component('Button', Button)
    app.component('Input', Input)
  },
}
