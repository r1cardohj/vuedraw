import { defineComponent, h, onScopeDispose, reactive, ref, watch, type PropType, type Ref, type VNode, type VNodeChild } from '@vue/runtime-core'
import { onKeydown, usePointer, usePresence } from '@vuedraw/core'
import type { LayoutEvent, Style } from '@vuedraw/renderer-interface'

export interface Rect {
  x: number
  y: number
  width: number
  height: number
}

export interface Size {
  width: number
  height: number
}

export type Side = 'top' | 'bottom' | 'left' | 'right'
export type Alignment = 'start' | 'center' | 'end'
export type Placement = Side | `${Side}-${Alignment}` | 'overlay'

export interface PositionOptions {
  placement?: Placement
  /** Gap between anchor and panel along the placed side. Default 6. */
  offset?: number
  /** Minimum distance kept from the viewport edges. Default 4. */
  edgeMargin?: number
  /** Flip to the opposite side when the requested one has less room. Default true. */
  flip?: boolean
  /** Slide along both axes to stay inside the viewport. Default true. */
  shift?: boolean
  /** For 'overlay': distance from the anchor top to the aligned point inside the panel. */
  overlayOffset?: number
}

export interface PositionResult {
  x: number
  y: number
  placement: Placement
  maxHeight: number
  maxWidth: number
}

const opposite: Record<Side, Side> = { top: 'bottom', bottom: 'top', left: 'right', right: 'left' }

function clamp(value: number, low: number, high: number): number {
  return Math.min(Math.max(value, low), high)
}

function alignCoord(anchorStart: number, anchorSize: number, panelSize: number, align: Alignment): number {
  if (align === 'start') return anchorStart
  if (align === 'end') return anchorStart + anchorSize - panelSize
  return anchorStart + (anchorSize - panelSize) / 2
}

/**
 * Places a panel beside an anchor in window coordinates: flips to the
 * opposite side when the requested one lacks room, then shifts inside the
 * viewport keeping edgeMargin. 'overlay' puts the panel's overlayOffset
 * point on the anchor's top-left, as a pop-up menu over its button.
 */
export function computePosition(anchor: Rect, panel: Size, viewport: Size, options: PositionOptions = {}): PositionResult {
  const offset = options.offset ?? 6
  const edgeMargin = options.edgeMargin ?? 4
  const flip = options.flip ?? true
  const shift = options.shift ?? true
  const placement = options.placement ?? 'bottom-start'
  const fullHeight = Math.max(0, viewport.height - edgeMargin * 2)
  const fullWidth = Math.max(0, viewport.width - edgeMargin * 2)

  if (placement === 'overlay') {
    const x = anchor.x
    const y = anchor.y - (options.overlayOffset ?? 0)
    return {
      x: shift ? clamp(x, edgeMargin, Math.max(edgeMargin, viewport.width - edgeMargin - panel.width)) : x,
      y: shift ? clamp(y, edgeMargin, Math.max(edgeMargin, viewport.height - edgeMargin - panel.height)) : y,
      placement,
      maxHeight: fullHeight,
      maxWidth: fullWidth,
    }
  }

  const dash = placement.indexOf('-')
  const side = (dash < 0 ? placement : placement.slice(0, dash)) as Side
  const align: Alignment = dash < 0 ? 'center' : placement.slice(dash + 1) as Alignment
  const space: Record<Side, number> = {
    top: anchor.y - offset - edgeMargin,
    bottom: viewport.height - edgeMargin - (anchor.y + anchor.height + offset),
    left: anchor.x - offset - edgeMargin,
    right: viewport.width - edgeMargin - (anchor.x + anchor.width + offset),
  }
  let chosen = side
  const needed = side === 'top' || side === 'bottom' ? panel.height : panel.width
  if (flip && space[side] < needed && space[opposite[side]] > space[side]) {
    chosen = opposite[side]
  }

  let x: number
  let y: number
  switch (chosen) {
    case 'top':
      x = alignCoord(anchor.x, anchor.width, panel.width, align)
      y = anchor.y - offset - panel.height
      break
    case 'bottom':
      x = alignCoord(anchor.x, anchor.width, panel.width, align)
      y = anchor.y + anchor.height + offset
      break
    case 'left':
      x = anchor.x - offset - panel.width
      y = alignCoord(anchor.y, anchor.height, panel.height, align)
      break
    case 'right':
      x = anchor.x + anchor.width + offset
      y = alignCoord(anchor.y, anchor.height, panel.height, align)
      break
  }
  if (shift) {
    x = clamp(x, edgeMargin, Math.max(edgeMargin, viewport.width - edgeMargin - panel.width))
    y = clamp(y, edgeMargin, Math.max(edgeMargin, viewport.height - edgeMargin - panel.height))
  }
  const vertical = chosen === 'top' || chosen === 'bottom'
  return {
    x,
    y,
    placement: (dash < 0 ? chosen : `${chosen}-${align}`) as Placement,
    maxHeight: vertical ? Math.max(0, space[chosen]) : fullHeight,
    maxWidth: vertical ? fullWidth : Math.max(0, space[chosen]),
  }
}

export function containsRect(rect: Rect, x: number, y: number): boolean {
  return x >= rect.x && y >= rect.y && x <= rect.x + rect.width && y <= rect.y + rect.height
}

export interface OverlayEntry {
  id: number
  anchor: Rect
  anchorId: number
  options: PositionOptions
  content: () => VNodeChild
  panelStyle: Style
  stage: 'enter' | 'shown' | 'leave'
  interactive: boolean
  catcher: boolean
  onSettle: () => void
  onOutsidePress: (() => void) | null
  measured: Size | null
  position: PositionResult | null
}

export type OverlayEntryFields = Omit<OverlayEntry, 'id' | 'measured' | 'position'>

export const overlayEntries = reactive<OverlayEntry[]>([])
let nextOverlayId = 1

export function registerOverlay(fields: OverlayEntryFields): OverlayEntry {
  overlayEntries.push({ ...fields, id: nextOverlayId++, measured: null, position: null })
  return overlayEntries[overlayEntries.length - 1]!
}

export function unregisterOverlay(id: number): void {
  const index = overlayEntries.findIndex((entry) => entry.id === id)
  if (index >= 0) overlayEntries.splice(index, 1)
}

/**
 * Measures an element as a popper anchor. Spread `update` as the element's
 * onLayout handler (`@layout` in templates) and pass `rect` to Popper.
 *
 * `active` gates reactive publishing: while it returns false the latest box
 * is kept but `rect` is left unchanged, so scrolling a closed overlay's
 * anchor does not re-render the view. While active, pure translation is
 * ignored too (the native attach pass follows the anchor); only a size
 * change republishes. Pass the overlay's open state.
 */
export function useAnchor(active?: () => boolean): { rect: Ref<Rect | null>; anchorId: Ref<number>; update: (event: LayoutEvent) => void } {
  const rect = ref<Rect | null>(null)
  const anchorId = ref(0)
  let latest: Rect | null = null
  const publish = (): void => {
    const next = latest
    if (!next) return
    const current = rect.value
    if (current && current.x === next.x && current.y === next.y && current.width === next.width && current.height === next.height) return
    rect.value = next
  }
  const update = (event: LayoutEvent): void => {
    latest = { x: event.x, y: event.y, width: event.width, height: event.height }
    if (event.id && anchorId.value !== event.id) anchorId.value = event.id
    if (!active) { publish(); return }
    if (!active()) return
    const current = rect.value
    if (!current || current.width !== latest.width || current.height !== latest.height) publish()
  }
  if (active) watch(active, (on) => { if (on) publish() })
  return { rect, anchorId, update }
}

export const Popper = defineComponent({
  name: 'VueDrawPopper',
  props: {
    open: { type: Boolean, default: false },
    anchor: { type: Object as PropType<Rect | null>, default: null },
    anchorId: { type: Number, default: 0 },
    placement: { type: String as PropType<Placement>, default: 'bottom-start' },
    offset: { type: Number, default: 6 },
    edgeMargin: { type: Number, default: 4 },
    flip: { type: Boolean, default: true },
    shift: { type: Boolean, default: true },
    overlayOffset: { type: Number, default: 0 },
    /** Swallow outside presses with a full-window catcher, as a pop-up menu does. */
    catcher: { type: Boolean, default: false },
    /** Close on outside press and Escape, emitting update:open false. */
    dismissable: { type: Boolean, default: true },
    panelStyle: { type: Object as PropType<Style>, default: () => ({}) },
  },
  emits: {
    'update:open': (_value: boolean) => true,
    dismiss: () => true,
  },
  setup(props, { emit, slots }) {
    const { present, stage, settle } = usePresence(() => props.open)
    let entry: OverlayEntry | null = null
    const drop = (): void => {
      if (entry) {
        unregisterOverlay(entry.id)
        entry = null
      }
    }
    watch(present, (mounted) => { if (!mounted) drop() })
    onScopeDispose(drop)
    const close = (): void => {
      emit('dismiss')
      emit('update:open', false)
    }
    return (): VNode | null => {
      if (!present.value || !props.anchor) {
        drop()
        return null
      }
      const fields: OverlayEntryFields = {
        anchor: props.anchor,
        anchorId: props.anchorId,
        options: {
          placement: props.placement,
          offset: props.offset,
          edgeMargin: props.edgeMargin,
          flip: props.flip,
          shift: props.shift,
          overlayOffset: props.overlayOffset,
        },
        content: () => slots.default?.(),
        panelStyle: props.panelStyle,
        stage: stage.value === 'leave' ? 'leave' : stage.value === 'shown' ? 'shown' : 'enter',
        interactive: true,
        catcher: props.catcher,
        onSettle: settle,
        onOutsidePress: props.dismissable ? close : null,
      }
      if (entry) Object.assign(entry, fields)
      else entry = registerOverlay(fields)
      return null
    }
  },
})

const OverlayPanel = defineComponent({
  name: 'VueDrawOverlayPanel',
  props: {
    entry: { type: Object as PropType<OverlayEntry>, required: true },
    viewport: { type: Object as PropType<Size>, required: true },
  },
  setup(props) {
    return (): VNode => {
      const entry = props.entry
      const ready = entry.measured !== null
      const attached = entry.anchorId > 0
      const position = computePosition(entry.anchor, entry.measured ?? { width: 0, height: 0 }, props.viewport, entry.options)
      entry.position = position
      const shown = entry.stage === 'shown' && ready && props.viewport.width > 0
      const side = position.placement.split('-')[0]
      const enterOffset = side === 'top' ? 'translateY(4px)'
        : side === 'bottom' ? 'translateY(-4px)'
        : side === 'left' ? 'translateX(4px)'
        : side === 'right' ? 'translateX(-4px)'
        : ''
      const children: VNode[] = []
      if (entry.catcher) {
        children.push(h('view', {
          style: { position: 'absolute', top: 0, left: 0, right: 0, bottom: 0, pointerEvents: 'auto' },
          onClick: () => entry.onOutsidePress?.(),
          onContextmenu: () => entry.onOutsidePress?.(),
        }))
      }
      children.push(h('view', {
        attach: attached ? {
          target: entry.anchorId,
          placement: entry.options.placement ?? 'bottom-start',
          offset: entry.options.offset ?? 6,
          edgeMargin: entry.options.edgeMargin ?? 4,
          overlayOffset: entry.options.overlayOffset ?? 0,
          flip: entry.options.flip ?? true,
          shift: entry.options.shift ?? true,
        } : undefined,
        style: {
          position: 'absolute',
          left: attached ? 0 : position.x,
          top: attached ? 0 : position.y,
          maxHeight: attached || !ready ? undefined : position.maxHeight,
          maxWidth: attached || !ready ? undefined : position.maxWidth,
          overflowY: 'hidden',
          pointerEvents: entry.interactive ? 'auto' : 'none',
          opacity: shown ? 1 : 0,
          transform: shown ? 'scale(1)' : `scale(0.96) ${enterOffset}`.trim(),
          transition: 'transform 150ms cubic-bezier(0.32, 0.72, 0, 1), opacity 120ms ease-out',
          ...entry.panelStyle,
        },
        onLayout: (event: LayoutEvent) => {
          if (!entry.measured) entry.measured = { width: event.width, height: event.height }
        },
        onTransitionEnd: () => entry.onSettle(),
      }, [entry.content()]))
      return h('view', { style: { position: 'absolute', top: 0, left: 0, right: 0, bottom: 0, pointerEvents: 'none' } }, children)
    }
  },
})

/**
 * Renders registered poppers above the window content. Place once near the
 * application root, after the content, alongside ToastHost.
 */
export const PopperHost = defineComponent({
  name: 'VueDrawPopperHost',
  setup() {
    const viewport = reactive<Size>({ width: 0, height: 0 })
    const pointer = usePointer()
    watch(pointer, (event) => {
      if (event.type !== 'pointerdown' && event.type !== 'contextmenu') return
      for (const entry of overlayEntries) {
        if (!entry.onOutsidePress || entry.catcher || entry.stage === 'leave') continue
        if (containsRect(entry.anchor, event.x, event.y)) continue
        const position = entry.position
        if (position && entry.measured && containsRect({ x: position.x, y: position.y, ...entry.measured }, event.x, event.y)) continue
        entry.onOutsidePress()
      }
    })
    const stopKeys = onKeydown((event) => {
      if (event.key !== 'Escape') return false
      for (let index = overlayEntries.length - 1; index >= 0; index--) {
        const entry = overlayEntries[index]!
        if (entry.onOutsidePress && entry.stage !== 'leave') {
          entry.onOutsidePress()
          return true
        }
      }
      return false
    })
    onScopeDispose(stopKeys)
    return (): VNode => h('view', {
      style: { position: 'absolute', top: 0, left: 0, right: 0, bottom: 0, zIndex: 80, pointerEvents: 'none' },
      onLayout: (event: LayoutEvent) => {
        viewport.width = event.width
        viewport.height = event.height
      },
    }, overlayEntries.map((entry) => h(OverlayPanel, { key: entry.id, entry, viewport })))
  },
})