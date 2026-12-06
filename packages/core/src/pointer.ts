import { shallowRef, type ShallowRef } from '@vue/reactivity'
import type { HostPointerEvent } from '@vuedraw/renderer-interface'

export interface PointerSnapshot {
  type: HostPointerEvent['type']
  x: number
  y: number
  targetId: number
  /** Hit element id followed by its ancestors, for hover containment. */
  path: number[]
}

const pointer = shallowRef<PointerSnapshot>({ type: 'pointermove', x: -1, y: -1, targetId: 0, path: [] })

export function updatePointer(event: HostPointerEvent, path: number[]): void {
  pointer.value = { type: event.type, x: event.x, y: event.y, targetId: event.targetId ?? 0, path }
}

/**
 * The latest pointer event in window coordinates, updated before the
 * event dispatches to elements. Subscribe to track hover or outside
 * presses without attaching handlers to every element.
 */
export function usePointer(): ShallowRef<PointerSnapshot> {
  return pointer
}