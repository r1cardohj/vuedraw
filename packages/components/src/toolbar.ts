import {
  defineComponent,
  h,
  inject,
  provide,
  ref,
  type InjectionKey,
  type PropType,
  type VNode,
} from '@vue/runtime-core'
import { usePointer } from '@vuedraw/core'
import type { Accessibility, HostElement } from '@vuedraw/renderer-interface'
import { Icon, type IconName } from './icon'
import { Tooltip } from './tooltip'

export type ToolbarSize = 'sm' | 'md'
export type ToolbarDirection = 'row' | 'column'

interface ToolbarContext {
  size: () => ToolbarSize
  direction: () => ToolbarDirection
}

const toolbarContext: InjectionKey<ToolbarContext> = Symbol('vuedrawToolbar')

function mergeStyle(attrs: Record<string, unknown>, base: Record<string, unknown>): Record<string, unknown> {
  const style = attrs.style
  if (typeof style === 'object' && style !== null && !Array.isArray(style)) {
    return { ...base, ...(style as Record<string, unknown>) }
  }
  return base
}

function accessibilityOf(attrs: Record<string, unknown>): Accessibility {
  const value = attrs.accessibility
  return typeof value === 'object' && value !== null && !Array.isArray(value)
    ? value as Accessibility
    : {}
}

export const Toolbar = defineComponent({
  name: 'VueDrawToolbar',
  inheritAttrs: false,
  props: {
    direction: { type: String as PropType<ToolbarDirection>, default: 'row' },
    size: { type: String as PropType<ToolbarSize>, default: 'md' },
    gap: { type: Number, default: 4 },
    wrap: { type: Boolean, default: false },
  },
  setup(props, { attrs, slots }) {
    provide(toolbarContext, {
      size: () => props.size as ToolbarSize,
      direction: () => props.direction as ToolbarDirection,
    })
    return () => h('view', {
      ...attrs,
      style: mergeStyle(attrs, {
        flexDirection: props.direction,
        alignItems: 'center',
        gap: props.gap,
        flexWrap: props.wrap ? 'wrap' : undefined,
      }),
      accessibility: { role: 'group', ...accessibilityOf(attrs) },
    }, slots.default?.())
  },
})

export const ToolbarButton = defineComponent({
  name: 'VueDrawToolbarButton',
  inheritAttrs: false,
  props: {
    icon: { type: String as PropType<IconName | ''>, default: '' },
    /** Visible text; also the accessible name when the button is icon-only. */
    label: { type: String, default: '' },
    /** Tooltip text. `null` (default) falls back to `label`; `''` hides it. */
    tooltip: { type: String as PropType<string | null>, default: null },
    active: { type: Boolean, default: false },
    disabled: { type: Boolean, default: false },
    size: { type: String as PropType<ToolbarSize | null>, default: null },
  },
  emits: {
    click: (_event: unknown) => true,
  },
  setup(props, { attrs, emit }) {
    const context = inject(toolbarContext, null)
    const element = ref<HostElement | null>(null)
    const pointer = usePointer()

    const size = (): ToolbarSize => (props.size as ToolbarSize | null) ?? context?.size() ?? 'md'
    const iconOnly = (): boolean => props.icon !== '' && props.label === ''
    const tip = (): string => {
      if (!iconOnly()) return props.tooltip ?? ''
      const text = props.tooltip === null ? props.label : props.tooltip
      return text ?? ''
    }

    const activate = (event: unknown): void => {
      if (!props.disabled) emit('click', event)
    }
    const keyDown = (event: { key: string }): void => {
      if (event.key === 'Enter' || event.key === ' ' || event.key === 'Spacebar') activate(event)
    }

    return (): VNode => {
      const dim = size() === 'sm' ? 24 : 28
      const iconSize = size() === 'sm' ? 14 : 16
      const iconOnlyHere = iconOnly()
      const id = element.value?.id
      const hovered = !props.disabled && id !== undefined && pointer.value.path.includes(id)
      const color = props.disabled ? '#9ca3af' : props.active ? '#1d4ed8' : hovered ? '#111827' : '#374151'
      const background = props.disabled
        ? '#00000000'
        : props.active ? '#2563eb1f' : hovered ? '#0000000f' : '#00000000'
      const children: VNode[] = []
      if (props.icon) {
        children.push(h(Icon, { name: props.icon, size: iconSize, color }))
      }
      if (props.label) {
        children.push(h('text', {
          style: { fontSize: size() === 'sm' ? 12 : 13, fontWeight: props.active ? 600 : 500, color },
        }, props.label))
      }
      const button = h('view', {
        ...attrs,
        ref: element,
        focusable: attrs.focusable ?? true,
        disabled: props.disabled,
        accessibility: {
          role: 'button',
          label: props.label || tip() || props.icon,
          ...accessibilityOf(attrs),
        },
        style: mergeStyle(attrs, {
          flexDirection: 'row',
          alignItems: 'center',
          justifyContent: 'center',
          gap: 6,
          height: dim,
          minWidth: dim,
          paddingLeft: iconOnlyHere ? 0 : 8,
          paddingRight: iconOnlyHere ? 0 : 10,
          borderRadius: 6,
          backgroundColor: background,
          opacity: props.disabled ? 0.4 : 1,
          flexShrink: 0,
        }),
        onClick: activate,
        onKeydown: [attrs.onKeydown, keyDown],
      }, children)
      const tipText = tip()
      return iconOnlyHere && tipText !== ''
        ? h(Tooltip, { text: tipText, disabled: props.disabled }, { default: () => button })
        : button
    }
  },
})

export const ToolbarSeparator = defineComponent({
  name: 'VueDrawToolbarSeparator',
  inheritAttrs: false,
  setup(_, { attrs }) {
    const context = inject(toolbarContext, null)
    return (): VNode => {
      const row = (context?.direction() ?? 'row') === 'row'
      const extent = (context?.size() ?? 'md') === 'sm' ? 14 : 18
      return h('view', {
        ...attrs,
        style: mergeStyle(attrs, row
          ? { width: 1, height: extent, marginLeft: 4, marginRight: 4, backgroundColor: '#d0d7de', flexShrink: 0 }
          : { height: 1, width: extent, marginTop: 4, marginBottom: 4, backgroundColor: '#d0d7de', flexShrink: 0 }),
      })
    }
  },
})
