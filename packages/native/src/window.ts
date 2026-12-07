import { invoke } from './invoke'

export interface OpenWindowOptions {
  title?: string
  width?: number
  height?: number
  /** Empty or `"main"` reuses the primary app bundle in a new goja/Vue runtime. */
  entry?: string
  /**
   * Reserved long-term for URL-loaded bundles; there is no plan to support it.
   * Use `entry` or omit to reuse the primary bundle.
   */
  url?: string
}

export interface OpenWindowResult {
  id: string
}

export type WindowCloseHandler = (id: string) => void

const closeListeners = new Set<WindowCloseHandler>()

function syncWindowCloseBridge(): void {
  ;(globalThis as typeof globalThis & { __vuedrawWindowClose?: (id: string) => void }).__vuedrawWindowClose = (
    id: string,
  ) => {
    for (const listener of closeListeners) {
      listener(id)
    }
  }
}

/**
 * Open an additional native window with its own goja runtime and Vue root.
 * Application menu and system tray stay process-wide on the primary window.
 */
export function openWindow(options: OpenWindowOptions = {}): Promise<OpenWindowResult> {
  return invoke<OpenWindowResult>('window.open', options)
}

/** Close a window by id. Omitting id closes the caller's window. Closing primary quits the app. */
export function closeWindow(id?: string): Promise<void> {
  return invoke('window.close', id ? { id } : {})
}

/** Bring a window to the front. Omitting id focuses the primary window. */
export function showWindow(id?: string): Promise<void> {
  return invoke('window.show', id ? { id } : {})
}

/** Alias for showWindow. */
export function focusWindow(id?: string): Promise<void> {
  return invoke('window.focus', id ? { id } : {})
}

/** Quit the process: close all windows, destroy tray, exit the host run loop. */
export function quitApp(): Promise<void> {
  return invoke('app.quit')
}

/** Subscribe to window close notifications (id of the closing window). */
export function onWindowClose(handler: WindowCloseHandler): () => void {
  closeListeners.add(handler)
  syncWindowCloseBridge()
  return () => {
    closeListeners.delete(handler)
  }
}
