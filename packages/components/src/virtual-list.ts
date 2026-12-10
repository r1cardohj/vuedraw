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

function scheduleFlush(run: () => void): void {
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
    /** Extra space after each row except the last; included in scroll metrics. */
    itemGap: { type: Number, default: 0 },
    overscan: { type: Number, default: 2 },
    itemKey: { type: Function as PropType<(item: any, index: number) => string | number>, default: undefined },
  },
  slots: Object as SlotsType<{
    default: { item: any, index: number }
    empty: Record<never, never>
  }>,
  setup(props, { attrs, slots }) {
    const viewportHeight = ref(0)
    const scrollPosition = ref(0)
    const measuredHeights = ref(new Map<string | number, number>())
    let rangeStart = -1
    let rangeEnd = -1
    let pendingHeights: Map<string | number, number> | null = null
    let flushScheduled = false

    function keyOf(item: unknown, index: number): string | number {
      return props.itemKey?.(item, index) ?? index
    }

    function heightAt(index: number): number {
      const estimate = Math.max(1, props.itemHeight)
      if (!props.variableHeight) return estimate
      const item = props.items[index]
      if (item === undefined) return estimate
      return measuredHeights.value.get(keyOf(item, index)) ?? estimate
    }

    function offsetsFor(count: number): number[] {
      const heights = new Array<number>(count)
      for (let index = 0; index < count; index += 1) heights[index] = heightAt(index)
      return rowOffsets(heights, Math.max(0, props.itemGap))
    }

    function flushHeights(): void {
      flushScheduled = false
      if (!pendingHeights) return
      measuredHeights.value = pendingHeights
      pendingHeights = null
    }

    function recordHeight(key: string | number, height: number): void {
      const published = measuredHeights.value.get(key)
      if (published === height) return
      if (!pendingHeights) pendingHeights = new Map(measuredHeights.value)
      if (pendingHeights.get(key) === height) return
      pendingHeights.set(key, height)
      if (flushScheduled) return
      flushScheduled = true
      // One reactive publish per frame of measures — not one per row (remeasure storm).
      scheduleFlush(flushHeights)
    }

    function layout(event: LayoutEvent): void {
      if (viewportHeight.value !== event.height) viewportHeight.value = event.height
      const overscan = Math.max(0, Math.floor(props.overscan))
      let start: number
      let end: number
      if (props.variableHeight) {
        const range = visibleRowRange(offsetsFor(props.items.length), event.scrollTop, event.height, overscan)
        start = range.start
        end = range.end
      } else {
        const itemHeight = Math.max(1, props.itemHeight)
        start = Math.max(0, Math.floor(event.scrollTop / itemHeight) - overscan)
        end = Math.min(props.items.length, Math.ceil((event.scrollTop + event.height) / itemHeight) + overscan)
      }
      // Only publish when the built window changes — pixel scrollTop churn must not
      // rebuild the child list (regression vs fixed-height VirtualList).
      if (start !== rangeStart || end !== rangeEnd) {
        rangeStart = start
        rangeEnd = end
        scrollPosition.value = event.scrollTop
      }
    }

    return () => {
      const estimate = Math.max(1, props.itemHeight)
      const gap = Math.max(0, props.itemGap)
      const stride = estimate + gap
      return h(ScrollView, {
        ...attrs,
        rangeItemHeight: stride,
        rangeOverscan: props.overscan,
        onLayout: [attrs.onLayout, layout],
      }, {
        default: () => {
          if (props.items.length === 0) return slots.empty?.({})
          const scrollTop = scrollPosition.value
          const overscan = Math.max(0, Math.floor(props.overscan))
          const offsets = props.variableHeight ? offsetsFor(props.items.length) : undefined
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
            const key = keyOf(item, index)
            children.push(h('view', {
              key,
              style: {
                width: '100%',
                flexShrink: 0,
                // Fixed mode locks the row; variable mode sizes to content and
                // records the measured height for spacers / window math.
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
        },
      })
    }
  },
})
