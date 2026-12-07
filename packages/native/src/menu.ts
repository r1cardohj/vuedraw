import { invoke } from './invoke'

export type MenuItemType = 'normal' | 'separator' | 'submenu'

export interface MenuItem {
  id?: string
  label?: string
  type?: MenuItemType
  accelerator?: string
  enabled?: boolean
  submenu?: MenuItem[]
}

export type MenuClickHandler = (id: string) => void

const listeners = new Set<MenuClickHandler>()

function syncMenuClickBridge(): void {
  ;(globalThis as typeof globalThis & { __vuedrawMenuClick?: (id: string) => void }).__vuedrawMenuClick = (id: string) => {
    for (const listener of listeners) {
      listener(id)
    }
  }
}

/** Install or replace the native application/window menu. */
export function setApplicationMenu(items: MenuItem[]): Promise<void> {
  return invoke('menu.set', { items })
}

/** Subscribe to native menu item clicks. Returns an unsubscribe function. */
export function onMenuClick(handler: MenuClickHandler): () => void {
  listeners.add(handler)
  syncMenuClickBridge()
  return () => {
    listeners.delete(handler)
  }
}
