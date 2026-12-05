import { defineComponent, h, inject, provide, ref, type InjectionKey, type Ref } from '@vue/runtime-core'
import { computed } from '@vuedraw/core'
import { Collapse } from './collapse'

type Key = string | number

const accordionOpen: InjectionKey<Ref<Key | null>> = Symbol('accordionOpen')

export const Accordion = defineComponent({
  name: 'Accordion',
  props: {
    initial: { type: [String, Number], default: null },
  },
  setup(props, { slots }) {
    const open = ref<Key | null>(props.initial as Key | null)
    provide(accordionOpen, open)
    return () => h('view', { style: { flexDirection: 'column', gap: 8 } }, slots.default?.())
  },
})

export const AccordionItem = defineComponent({
  name: 'AccordionItem',
  inheritAttrs: false,
  props: {
    itemKey: { type: [String, Number], required: true },
    duration: { type: Number, default: 250 },
    ease: { type: String, default: 'ease-out' },
  },
  setup(props, { slots, attrs }) {
    const open = inject(accordionOpen)!
    const isOpen = computed(() => open.value === props.itemKey)
    return () => h('view', { style: { flexDirection: 'column' } }, [
      h('button', {
        ...attrs,
        onClick: () => {
          open.value = isOpen.value ? null : (props.itemKey as Key)
        },
      }, slots.header?.()),
      h(Collapse, { open: isOpen.value, duration: props.duration, ease: props.ease }, slots.default),
    ])
  },
})