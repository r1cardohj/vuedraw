import { defineComponent, h, onUnmounted, ref } from '@vue/runtime-core'
import type { PointerEvent, WheelEvent } from '@vuedraw/renderer-interface'

function clamp(value: number, maximum: number): number {
  return Math.min(Math.max(0, value), maximum)
}

export const ScrollView = defineComponent({
  name: 'ScrollView',
  inheritAttrs: false,
  setup(_, { attrs, slots }) {
    const scrollTop = ref(0)
    let targetScrollTop = 0
    let animationFrame: number | null = null
    let previousTimestamp: number | null = null
    let dragging = false
    let dragStartY = 0
    let dragStartScrollTop = 0
    let dragMaxScrollY = 0
    let dragTrackHeight = 0
    let dragThumbHeight = 0
    let pendingDragY = 0

    function cancelAnimation(): void {
      if (animationFrame !== null && globalThis.cancelAnimationFrame) {
        globalThis.cancelAnimationFrame(animationFrame)
      }
      animationFrame = null
      previousTimestamp = null
    }

    function animate(timestamp: number): void {
      animationFrame = null
      if (dragging) return
      const elapsed = previousTimestamp === null
        ? 1000 / 60
        : Math.max(0, timestamp - previousTimestamp)
      previousTimestamp = timestamp
      const remaining = targetScrollTop - scrollTop.value
      const next = scrollTop.value + remaining * (1 - Math.exp(-elapsed / 1000 * 18))
      scrollTop.value = Math.abs(targetScrollTop - next) < 0.1 ? targetScrollTop : next
      if (scrollTop.value !== targetScrollTop) {
        animationFrame = globalThis.requestAnimationFrame(animate)
      } else {
        previousTimestamp = null
      }
    }

    function animateTo(value: number, maximum: number): void {
      targetScrollTop = clamp(value, maximum)
      if (Math.abs(targetScrollTop - scrollTop.value) < 0.1) {
        scrollTop.value = targetScrollTop
        return
      }
      if (!globalThis.requestAnimationFrame) {
        scrollTop.value = targetScrollTop
        return
      }
      if (animationFrame === null) {
        previousTimestamp = null
        animationFrame = globalThis.requestAnimationFrame(animate)
      }
    }

    function setImmediately(value: number, maximum: number): void {
      cancelAnimation()
      targetScrollTop = clamp(value, maximum)
      scrollTop.value = targetScrollTop
    }

    function wheel(event: WheelEvent): void {
      if (dragging) return
      animateTo(targetScrollTop + event.deltaY, event.maxScrollY)
    }

    function pointerDown(event: PointerEvent): void {
      const scrollbar = event.scrollbar
      if (!scrollbar) return
      if (scrollbar.thumb) {
        dragging = true
        dragStartY = event.y
        dragStartScrollTop = event.scrollTop ?? 0
        dragMaxScrollY = event.maxScrollY ?? 0
        dragTrackHeight = scrollbar.trackHeight
        dragThumbHeight = scrollbar.thumbHeight
        pendingDragY = event.y
        cancelAnimation()
        return
      }
      const direction = event.y < scrollbar.thumbY ? -1 : 1
      animateTo(targetScrollTop + direction * scrollbar.trackHeight, event.maxScrollY ?? 0)
    }

    function applyDrag(): void {
      animationFrame = null
      if (!dragging) return
      const travel = Math.max(1, dragTrackHeight - dragThumbHeight)
      setImmediately(dragStartScrollTop + (pendingDragY - dragStartY) * dragMaxScrollY / travel, dragMaxScrollY)
    }

    function pointerMove(event: PointerEvent): void {
      if (!dragging) return
      pendingDragY = event.y
      if (!globalThis.requestAnimationFrame) {
        applyDrag()
      } else if (animationFrame === null) {
        animationFrame = globalThis.requestAnimationFrame(applyDrag)
      }
    }

    function pointerUp(event: PointerEvent): void {
      if (!dragging) return
      pendingDragY = event.y
      cancelAnimation()
      applyDrag()
      dragging = false
    }

    onUnmounted(cancelAnimation)

    return () => h('scrollview', {
      ...attrs,
      scrollTop: scrollTop.value,
      onWheel: [attrs.onWheel, wheel],
      onPointerdown: [attrs.onPointerdown, pointerDown],
      onPointermove: [attrs.onPointermove, pointerMove],
      onPointerup: [attrs.onPointerup, pointerUp],
    }, slots.default?.({ scrollTop: scrollTop.value }))
  },
})
