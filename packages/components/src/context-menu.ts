import { defineComponent, h, onScopeDispose, ref, watch, type PropType, type VNode } from '@vue/runtime-core'
import { onKeydown } from '@vuedraw/core'
import type { HostPointerEvent } from '@vuedraw/renderer-interface'
import { glass } from './glass'
import { Popper, type Rect } from './popper'

export interface ContextMenuItem {
  label?: string
  value?: string | number
  disabled?: boolean
  separator?: boolean
  /** Hint text shown at the item's trailing edge, e.g. '⌘C'. */
  shortcut?: string
}

const itemHeight = 30
const separatorHeight = 9
const menuPadding = 6

/**
 * Wraps content and opens a menu at the pointer on right click (or
 * Ctrl+click on macOS). Emits `select` with the chosen item. Requires a
 * PopperHost near the application root.
 */
export const ContextMenu = defineComponent({
  name: 'VueDrawContextMenu',
  props: {
    items: { type: Array as PropType<ContextMenuItem[]>, required: true },
    minWidth: { type: Number, default: 180 },
  },
  emits: {
    select: (_item: ContextMenuItem) => true,
    'update:open': (_open: boolean) => true,
  },
  setup(props, { emit, slots }) {
    const open = ref(false)
    const point = ref<Rect | null>(null)
    const activeIndex = ref(-1)

    const setOpen = (value: boolean): void => {
      open.value = value
      emit('update:open', value)
    }

    const choose = (index: number): void => {
      const item = props.items[index]
      if (!item || item.separator || item.disabled) return
      emit('select', item)
      setOpen(false)
    }

    const step = (direction: number): void => {
      const count = props.items.length
      if (count === 0) return
      let index = activeIndex.value
      for (let i = 0; i < count; i++) {
        index = (index + direction + count) % count
        const item = props.items[index]!
        if (!item.separator && !item.disabled) {
          activeIndex.value = index
          return
        }
      }
    }

    watch(open, (isOpen) => {
      if (isOpen) activeIndex.value = -1
    })

    const stopKeys = onKeydown((event) => {
      if (!open.value) return false
      if (event.key === 'ArrowDown') { step(1); return true }
      if (event.key === 'ArrowUp') { step(-1); return true }
      if (event.key === 'Enter' && activeIndex.value >= 0) { choose(activeIndex.value); return true }
      return false
    })
    onScopeDispose(stopKeys)

    const item = (entry: ContextMenuItem, index: number): VNode => {
      if (entry.separator) {
        return h('view', {
          key: index,
          style: { height: 1, marginTop: 4, marginBottom: 4, backgroundColor: '#00000014', flexShrink: 0 },
        })
      }
      const active = index === activeIndex.value
      const color = entry.disabled ? glass.muted : active ? '#FFFFFF' : glass.label
      return h('view', {
        key: index,
        style: {
          flexDirection: 'row',
          alignItems: 'center',
          gap: 12,
          height: itemHeight,
          flexShrink: 0,
          borderRadius: 10,
          paddingLeft: 10,
          paddingRight: 10,
          backgroundColor: active ? glass.blue : '#00000000',
        },
        onPointermove: () => {
          if (!entry.disabled) activeIndex.value = index
        },
        onClick: () => choose(index),
      }, [
        h('text', { style: { flexGrow: 1, fontSize: 13, color } }, entry.label ?? ''),
        entry.shortcut
          ? h('text', { style: { fontSize: 12, color: active ? '#FFFFFFCC' : glass.muted } }, entry.shortcut)
          : null,
      ])
    }

    return (): VNode => h('view', {
      onContextmenu: (event: HostPointerEvent) => {
        point.value = { x: event.x, y: event.y, width: 0, height: 0 }
        setOpen(true)
      },
    }, [
      slots.default?.(),
      h(Popper, {
        open: open.value,
        anchor: point.value,
        placement: 'bottom-start',
        offset: 0,
        catcher: true,
        'onUpdate:open': setOpen,
        panelStyle: {
          minWidth: props.minWidth,
          alignItems: 'stretch',
          borderRadius: 12,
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
        default: () => props.items.map(item),
      }),
    ])
  },
})