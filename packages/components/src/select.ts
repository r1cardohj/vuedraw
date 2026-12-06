import { defineComponent, h, onScopeDispose, ref, watch, type PropType, type VNode } from '@vue/runtime-core'
import { onKeydown } from '@vuedraw/core'
import { glass } from './glass'
import { Popper, useAnchor, type Rect } from './popper'

export interface SelectOption {
  label?: string
  value?: string | number
  disabled?: boolean
  separator?: boolean
}

const itemHeight = 30
const separatorHeight = 9
const menuPadding = 6

export const Select = defineComponent({
  name: 'VueDrawSelect',
  props: {
    modelValue: { type: [String, Number] as PropType<string | number | null>, default: null },
    options: { type: Array as PropType<SelectOption[]>, required: true },
    placeholder: { type: String, default: 'Select…' },
    disabled: { type: Boolean, default: false },
    width: { type: Number, default: 180 },
  },
  emits: {
    'update:modelValue': (_value: string | number) => true,
    change: (_value: string | number) => true,
  },
  setup(props, { emit }) {
    const open = ref(false)
    const anchor = useAnchor(() => open.value)
    const activeIndex = ref(-1)

    const selectedIndex = (): number => props.options.findIndex((option) => !option.separator && option.value === props.modelValue)

    const choose = (index: number): void => {
      const option = props.options[index]
      if (!option || option.separator || option.disabled || option.value == null) return
      emit('update:modelValue', option.value)
      emit('change', option.value)
      open.value = false
    }

    const step = (direction: number): void => {
      const count = props.options.length
      let index = activeIndex.value
      for (let i = 0; i < count; i++) {
        index = (index + direction + count) % count
        const option = props.options[index]!
        if (!option.separator && !option.disabled) {
          activeIndex.value = index
          return
        }
      }
    }

    watch(open, (isOpen) => {
      if (isOpen) activeIndex.value = selectedIndex()
    })

    const stopKeys = onKeydown((event) => {
      if (!open.value) return false
      if (event.key === 'ArrowDown') { step(1); return true }
      if (event.key === 'ArrowUp') { step(-1); return true }
      if (event.key === 'Enter' && activeIndex.value >= 0) { choose(activeIndex.value); return true }
      return false
    })
    onScopeDispose(stopKeys)

    const overlayOffset = (): number => {
      const selected = selectedIndex()
      let offset = menuPadding
      for (let i = 0; i < selected; i++) {
        offset += props.options[i]!.separator ? separatorHeight : itemHeight
      }
      return offset
    }

    const chevron = (glyph: string): VNode =>
      h('text', { style: { fontSize: 7, lineHeight: 1, color: glass.label } }, glyph)

    const item = (option: SelectOption, index: number): VNode => {
      if (option.separator) {
        return h('view', {
          key: index,
          style: { height: 1, marginTop: 4, marginBottom: 4, backgroundColor: '#00000014', flexShrink: 0 },
        })
      }
      const active = index === activeIndex.value
      const selected = option.value === props.modelValue
      const color = option.disabled ? glass.muted : active ? '#FFFFFF' : glass.label
      return h('view', {
        key: index,
        style: {
          flexDirection: 'row',
          alignItems: 'center',
          gap: 6,
          height: itemHeight,
          flexShrink: 0,
          borderRadius: 10,
          paddingLeft: 8,
          paddingRight: 10,
          backgroundColor: active ? glass.blue : '#00000000',
        },
        onPointermove: () => {
          if (!option.disabled) activeIndex.value = index
        },
        onClick: () => choose(index),
      }, [
        h('text', {
          style: { width: 14, fontSize: 12, fontWeight: 700, color: active ? '#FFFFFF' : glass.blue, opacity: selected ? 1 : 0 },
        }, '✓'),
        h('text', { style: { flexGrow: 1, fontSize: 13, color } }, option.label ?? ''),
      ])
    }

    return (): VNode => {
      const selected = props.options.find((option) => !option.separator && option.value === props.modelValue)
      const rect: Rect | null = anchor.rect.value
      return h('view', {}, [
        h('view', {
          style: {
            flexDirection: 'row',
            alignItems: 'center',
            gap: 8,
            width: props.width,
            height: 28,
            borderRadius: 14,
            borderWidth: 1,
            borderColor: '#FFFFFF66',
            backgroundColor: '#78788024',
            paddingLeft: 10,
            paddingRight: 6,
            opacity: props.disabled ? 0.5 : 1,
          },
          onLayout: anchor.update,
          onClick: () => {
            if (!props.disabled) open.value = !open.value
          },
        }, [
          h('text', {
            style: { flexGrow: 1, fontSize: 13, color: selected ? glass.label : glass.muted },
          }, selected?.label ?? props.placeholder),
          h('view', {
            style: {
              width: 18,
              height: 18,
              borderRadius: 9,
              backgroundColor: '#78788033',
              alignItems: 'center',
              justifyContent: 'center',
              gap: 1,
            },
          }, [chevron('▲'), chevron('▼')]),
        ]),
        h(Popper, {
          open: open.value,
          anchor: rect,
          anchorId: anchor.anchorId.value,
          placement: selectedIndex() >= 0 ? 'overlay' : 'bottom-start',
          offset: 4,
          overlayOffset: overlayOffset(),
          catcher: true,
          'onUpdate:open': (value: boolean) => { open.value = value },
          panelStyle: {
            minWidth: rect?.width ?? props.width,
            alignItems: 'stretch',
            borderRadius: 16,
            borderWidth: 1,
            borderColor: '#FFFFFF80',
            backgroundColor: '#FFFFFFFA',
            boxShadow: '0 10px 30px #00000029, 0 2px 8px #00000014',
            paddingTop: menuPadding,
            paddingBottom: menuPadding,
            paddingLeft: menuPadding,
            paddingRight: menuPadding,
          },
        }, {
          default: () => props.options.map(item),
        }),
      ])
    }
  },
})