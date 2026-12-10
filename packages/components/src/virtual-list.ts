import { defineComponent, h, ref, type PropType, type SlotsType } from '@vue/runtime-core'
import type { LayoutEvent } from '@vuedraw/renderer-interface'
import { ScrollView } from './scroll-view'

/** Prefix offsets [0..n] for variable-height rows (height + optional gap after each but the last). */
export function rowOffsets(heights: number[], gap = 0): number[] {
  const offsets = new Array(heights.length + 1)
  offsets[0] = 0
  for (let index = 0; index < heights.length; index += 1) {
    const trailing = index < heights.length - 1 ? gap : 0
    offsets[index + 1] = offsets[index]! + Math.max(0, heights[index]!) + trailing
  }
  return offsets
}

/** Largest index whose offset is <= y; clamps to [0, offsets.length - 1]. */
export function rowIndexAt(offsets: number[], y: number): number {
  if (offsets.length <= 1) return 0
  let low = 0
  let high = offsets.length - 1
  while (low < high) {
    const mid = (low + high + 1) >> 1
    if (offsets[mid]! <= y) low = mid
    else high = mid - 1
  }
  return Math.min(low, offsets.length - 2)
}

export function visibleRowRange(
  offsets: number[],
  scrollTop: number,
  viewportHeight: number,
  overscan: number,
): { start: number; end: number } {
  const count = Math.max(0, offsets.length - 1)
  if (count === 0) return { start: 0, end: 0 }
  const start = Math.max(0, rowIndexAt(offsets, Math.max(0, scrollTop)) - overscan)
  const bottom = Math.max(0, scrollTop) + Math.max(0, viewportHeight)
  let end = rowIndexAt(offsets, bottom) + 1 + overscan
  if (end < count && offsets[end]! < bottom) end += 1
  return { start, end: Math.min(count, Math.max(start, end)) }
}

/** Content-local scrollTop + viewport from a layout event (own scroll or ancestor clip). */
export function windowFromLayout(
  event: LayoutEvent,
  contentTall: boolean,
): { scrollTop: number; viewportHeight: number } {
  if (contentTall) {
    const clipTop = event.clipTop
    const clipHeight = event.clipHeight
    if (typeof clipTop === 'number' && typeof clipHeight === 'number' && clipHeight > 0) {
      return {
        scrollTop: Math.max(0, clipTop - event.y),
        viewportHeight: Math.max(0, clipHeight),
      }
    }
    // Tests / first paint without a clip: treat negative y as scrolled content.
    return {
      scrollTop: Math.max(0, -event.y),
      viewportHeight: Math.max(1, event.clipHeight ?? 800),
    }
  }
  return {
    scrollTop: Math.max(0, event.scrollTop),
    viewportHeight: Math.max(0, event.height),
  }
}

function scheduleFlush(run: () => void): void {
  if (typeof requestAnimationFrame === 'function') {
    requestAnimationFrame(run)
    return
  }
  if (typeof queueMicrotask === 'function') {
    queueMicrotask(run)
    return
  }
  setTimeout(run, 0)
}

export const VirtualList = defineComponent({
  name: 'VirtualList',
  inheritAttrs: false,
  props: {
    items: { type: Array as PropType<unknown[]>, required: true },
    /** Fixed row height, or estimated height when `variableHeight` is set. */
    itemHeight: { type: Number, required: true },
    /** Measure rows via onLayout and window with prefix offsets (clip-aware). */
    variableHeight: { type: Boolean, default: false },
    /**
     * Content-tall list (mygo MadeWhileShown): render a plain `view` as high as
     * its rows; window by the nearest scrolling ancestor's clip. Parent
     * ScrollView owns scrolling — do not nest this inside another VirtualList scroll.
     */
    contentTall: { type: Boolean, default: false },
    /** Extra space after each row except the last; included in scroll metrics. */
    itemGap: { type: Number, default: 0 },
    overscan: { type: Number, default: 2 },
    itemKey: { type: Function as PropType<(item: any, index: number) => string | number>, default: undefined },
    /**
     * Precomputed keys, index-aligned with `items`. Callers that already keep a
     * key list (the markdown preview does) pass it to avoid calling `itemKey`
     * for every row on each items change.
     */
    itemKeys: { type: Array as PropType<(string | number)[]>, default: undefined },
  },
  slots: Object as SlotsType<{
    default: { item: any, index: number }
    empty: Record<never, never>
  }>,
  setup(props, { attrs, slots }) {
    const viewportHeight = ref(0)
    const scrollPosition = ref(0)
    /** Version bump only when published heights change — drives spacer rebuilds. */
    const heightsVersion = ref(0)
    const measuredHeights = new Map<string | number, number>()
    let rangeStart = -1
    let rangeEnd = -1
    let pendingHeights: Map<string | number, number> | null = null
    let flushScheduled = false
    let cachedOffsets: number[] | null = null
    let cachedOffsetsFor = -1
    let cachedOffsetsVersion = -1
    let itemsEpoch = 0
    let lastItems = props.items
    let cachedKeys: (string | number)[] | null = null
    let cachedKeysItems: unknown[] | null = null
    let cachedKeysItemKey: unknown = undefined

    function keyOf(item: unknown, index: number): string | number {
      return props.itemKey?.(item, index) ?? index
    }

    /** Keys for every item, computed at most once per items identity. */
    function keysFor(): (string | number)[] {
      const provided = props.itemKeys
      if (provided && provided.length === props.items.length) return provided
      if (cachedKeys && cachedKeysItems === props.items && cachedKeysItemKey === props.itemKey) {
        return cachedKeys
      }
      const keys = new Array<string | number>(props.items.length)
      for (let index = 0; index < keys.length; index += 1) {
        keys[index] = keyOf(props.items[index], index)
      }
      cachedKeys = keys
      cachedKeysItems = props.items
      cachedKeysItemKey = props.itemKey
      return keys
    }

    /** Stable estimate for unmeasured rows — never a running average (avoids spacer thrash). */
    function estimateHeight(): number {
      return Math.max(1, props.itemHeight)
    }

    function offsetsFor(count: number): number[] {
      if (
        cachedOffsets
        && cachedOffsetsFor === count
        && cachedOffsetsVersion === heightsVersion.value
      ) {
        return cachedOffsets
      }
      const estimate = estimateHeight()
      const keys = keysFor()
      const heights = new Array<number>(count)
      for (let index = 0; index < count; index += 1) {
        heights[index] = measuredHeights.get(keys[index]!) ?? estimate
      }
      cachedOffsets = rowOffsets(heights, Math.max(0, props.itemGap))
      cachedOffsetsFor = count
      cachedOffsetsVersion = heightsVersion.value
      return cachedOffsets
    }

    function flushHeights(): void {
      flushScheduled = false
      if (!pendingHeights) return
      let changed = false
      for (const [key, height] of pendingHeights) {
        if (measuredHeights.get(key) === height) continue
        measuredHeights.set(key, height)
        changed = true
      }
      pendingHeights = null
      if (!changed) return
      cachedOffsets = null
      // One reactive tick per frame of measures — not one Map alloc per row.
      heightsVersion.value += 1
    }

    function recordHeight(key: string | number, height: number): void {
      const rounded = Math.round(height)
      if (rounded <= 0) return
      if (measuredHeights.get(key) === rounded) return
      if (!pendingHeights) pendingHeights = new Map()
      if (pendingHeights.get(key) === rounded) return
      pendingHeights.set(key, rounded)
      if (flushScheduled) return
      flushScheduled = true
      scheduleFlush(flushHeights)
    }

    function applyWindow(scrollTop: number, viewport: number): void {
      const overscan = Math.max(0, Math.floor(props.overscan))
      let start: number
      let end: number
      if (props.variableHeight) {
        const range = visibleRowRange(offsetsFor(props.items.length), scrollTop, viewport, overscan)
        start = range.start
        end = range.end
      } else {
        const itemHeight = Math.max(1, props.itemHeight)
        start = Math.max(0, Math.floor(scrollTop / itemHeight) - overscan)
        end = Math.min(props.items.length, Math.ceil((scrollTop + viewport) / itemHeight) + overscan)
      }
      // Only publish when the built window changes — pixel scrollTop churn must not
      // rebuild the child list (regression vs fixed-height VirtualList).
      if (start !== rangeStart || end !== rangeEnd) {
        rangeStart = start
        rangeEnd = end
        viewportHeight.value = viewport
        scrollPosition.value = scrollTop
      }
    }

    function layout(event: LayoutEvent): void {
      const window = windowFromLayout(event, props.contentTall)
      applyWindow(window.scrollTop, window.viewportHeight)
    }

    return () => {
      if (props.items !== lastItems) {
        lastItems = props.items
        itemsEpoch += 1
        // Drop heights for keys that vanished; keep the rest (mygo keeps by key).
        // Heights are only recorded for mounted rows, so the map normally stays
        // near the window size: scanning every item on each parse is wasted
        // work. Prune only once the map has clearly outgrown the list.
        if (props.variableHeight && measuredHeights.size > 256 + props.items.length) {
          const live = new Set<string | number>(keysFor())
          for (const key of measuredHeights.keys()) {
            if (!live.has(key)) measuredHeights.delete(key)
          }
        }
        cachedOffsets = null
        rangeStart = -1
        rangeEnd = -1
      }
      // Touch heightsVersion so spacer math re-runs after measure flushes.
      const _heights = heightsVersion.value
      void _heights
      void itemsEpoch

      const estimate = estimateHeight()
      const gap = Math.max(0, props.itemGap)
      // Stable host coalescing stride — must NOT track measured averages
      // (changing RangeItemHeight re-dirties native layout every flush).
      const stride = Math.max(1, props.itemHeight) + gap
      const rootProps = {
        ...attrs,
        rangeItemHeight: stride,
        rangeOverscan: props.overscan,
        onLayout: [attrs.onLayout, layout],
      }
      const body = () => {
        if (props.items.length === 0) return slots.empty?.({})
        const scrollTop = scrollPosition.value
        const overscan = Math.max(0, Math.floor(props.overscan))
        const offsets = props.variableHeight ? offsetsFor(props.items.length) : undefined
        const keys = props.variableHeight ? keysFor() : undefined
        let start: number
        let end: number
        if (offsets) {
          const range = visibleRowRange(offsets, scrollTop, viewportHeight.value, overscan)
          start = range.start
          end = range.end
        } else {
          start = Math.max(0, Math.floor(scrollTop / estimate) - overscan)
          end = Math.min(
            props.items.length,
            Math.ceil((scrollTop + viewportHeight.value) / estimate) + overscan,
          )
        }
        // First paint before any layout: show a screen of estimated rows.
        if (rangeStart < 0 && rangeEnd < 0 && viewportHeight.value <= 0) {
          start = 0
          end = Math.min(props.items.length, overscan * 2 + Math.ceil(800 / estimate))
        }
        const children = []
        if (start > 0) {
          const before = offsets ? offsets[start]! : start * estimate
          children.push(h('view', {
            key: '$start',
            style: { width: '100%', height: before, flexShrink: 0 },
          }))
        }
        for (let index = start; index < end; index += 1) {
          const item = props.items[index]
          const key = keys ? keys[index]! : keyOf(item, index)
          children.push(h('view', {
            key,
            style: {
              width: '100%',
              flexShrink: 0,
              ...(props.variableHeight ? {} : { height: estimate }),
              marginBottom: index < props.items.length - 1 ? gap : 0,
            },
            onLayout: props.variableHeight
              ? (event: LayoutEvent) => {
                  if (event.height <= 0) return
                  recordHeight(key, event.height)
                }
              : undefined,
          }, slots.default?.({ item, index })))
        }
        if (end < props.items.length) {
          const after = offsets
            ? offsets[offsets.length - 1]! - offsets[end]!
            : (props.items.length - end) * estimate
          children.push(h('view', {
            key: '$end',
            style: { width: '100%', height: Math.max(0, after), flexShrink: 0 },
          }))
        }
        return children
      }

      if (props.contentTall) {
        return h('view', rootProps, body)
      }
      return h(ScrollView, rootProps, { default: body })
    }
  },
})
