import { shallowRef, type ShallowRef } from '@vue/reactivity'
import type { HostPointerEvent } from '@vuedraw/renderer-interface'

export interface PointerSnapshot {
  type: HostPointerEvent['type']
  x: number
  y: number
  targetId: number
}

const pointer = shallowRef<PointerSnapshot>({ type: 'pointermove', x: -1, y: -1, targetId: 0 })

export function updatePointer(event: HostPointerEvent): void {
  pointer.value = { type: event.type, x: event.x, y: event.y, targetId: event.targetId ?? 0 }
}

/**
 * The latest pointer event in window coordinates, updated before the
 * event dispatches to elements. Subscribe to track hover or outside
 * presses without attaching handlers to every element.
 */
export function usePointer(): ShallowRef<PointerSnapshot> {
  return pointer
}