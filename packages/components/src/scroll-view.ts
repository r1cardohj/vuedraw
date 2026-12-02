import { defineComponent, h } from '@vue/runtime-core'

export const ScrollView = defineComponent({
  name: 'ScrollView',
  inheritAttrs: false,
  setup(_, { attrs, slots }) {
    return () => h('scrollview', attrs, slots.default?.())
  },
})
