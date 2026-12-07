import type { MenuItem } from './menu'
import { invoke } from './invoke'

export interface TrayOptions {
  tooltip?: string
  /** Absolute path to an .ico (Windows) or image file (macOS). Empty uses the app icon. */
  image?: string
}

export type TrayClickHandler = () => void
export type TrayMenuClickHandler = (id: string) => void

const clickListeners = new Set<TrayClickHandler>()
const menuClickListeners = new Set<TrayMenuClickHandler>()

function syncTrayClickBridge(): void {
  ;(globalThis as typeof globalThis & { __vuedrawTrayClick?: () => void }).__vuedrawTrayClick = () => {
    for (const listener of clickListeners) {
      listener()
    }
  }
}

function syncTrayMenuClickBridge(): void {
  ;(globalThis as typeof globalThis & { __vuedrawTrayMenuClick?: (id: string) => void }).__vuedrawTrayMenuClick = (
    id: string,
  ) => {
    for (const listener of menuClickListeners) {
      listener(id)
    }
  }
}

/** Create or replace the native system tray icon (Windows / macOS). */
export function createTray(options: TrayOptions = {}): Promise<void> {
  return invoke('tray.create', options)
}

/** Update the tray tooltip. */
export function setTrayTooltip(tooltip: string): Promise<void> {
  return invoke('tray.setTooltip', { tooltip })
}

/** Update the tray icon image. */
export function setTrayImage(image: string): Promise<void> {
  return invoke('tray.setImage', { image })
}

/**
 * Install a flat context menu for the tray icon.
 * Top-level leaves are allowed (unlike the application menu bar).
 */
export function setTrayContextMenu(items: MenuItem[]): Promise<void> {
  return invoke('tray.setContextMenu', { items })
}

/** Remove the tray icon. */
export function destroyTray(): Promise<void> {
  return invoke('tray.destroy')
}

/** Subscribe to left-clicks on the tray icon. Returns an unsubscribe function. */
export function onTrayClick(handler: TrayClickHandler): () => void {
  clickListeners.add(handler)
  syncTrayClickBridge()
  return () => {
    clickListeners.delete(handler)
  }
}

/** Subscribe to tray context-menu item clicks. Returns an unsubscribe function. */
export function onTrayMenuClick(handler: TrayMenuClickHandler): () => void {
  menuClickListeners.add(handler)
  syncTrayMenuClickBridge()
  return () => {
    menuClickListeners.delete(handler)
  }
}
