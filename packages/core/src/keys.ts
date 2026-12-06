import type { HostKeyEvent } from '@vuedraw/renderer-interface'

export type KeydownListener = (event: HostKeyEvent) => boolean | void

const listeners = new Set<KeydownListener>()

/**
 * Subscribes to keydown events that the focused element did not handle.
 * Listeners run last-registered first; return true to consume the event.
 * Returns an unsubscribe function.
 */
export function onKeydown(listener: KeydownListener): () => void {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

export function dispatchGlobalKey(event: HostKeyEvent): boolean {
  for (const listener of [...listeners].reverse()) {
    if (listener(event) === true) return true
  }
  return false
}