import { reactive } from 'vue'

export type ToastKind = 'info' | 'success' | 'warning' | 'error'

export interface ToastItem {
  id: number
  message: string
  kind: ToastKind
  leaving: boolean
  timer: number
}

export const toastItems = reactive<ToastItem[]>([])
let nextToastId = 1

export const maxVisibleToasts = 3

export interface ToastOptions {
  kind?: ToastKind
  duration?: number
}

function arm(item: ToastItem, duration: number): void {
  if (item.timer !== 0) clearTimeout(item.timer)
  item.timer = duration > 0 ? (setTimeout(() => { item.leaving = true }, duration) as unknown as number) : 0
}

export function showToast(message: string, options: ToastOptions = {}): number {
  const duration = options.duration ?? 2600
  const existing = toastItems.find((entry) => entry.message === message && !entry.leaving)
  if (existing) {
    existing.kind = options.kind ?? existing.kind
    arm(existing, duration)
    return existing.id
  }
  const item: ToastItem = {
    id: nextToastId++,
    message,
    kind: options.kind ?? 'info',
    leaving: false,
    timer: 0,
  }
  toastItems.push(item)
  const stored = toastItems[toastItems.length - 1]!
  arm(stored, duration)
  const showing = toastItems.filter((entry) => !entry.leaving)
  for (let i = 0; i < showing.length - maxVisibleToasts; i++) {
    showing[i]!.leaving = true
  }
  return item.id
}

export function dismissToast(id: number): void {
  const item = toastItems.find((entry) => entry.id === id)
  if (item) {
    if (item.timer !== 0) clearTimeout(item.timer)
    item.leaving = true
  }
}

export function removeToast(id: number): void {
  const index = toastItems.findIndex((entry) => entry.id === id)
  if (index >= 0) toastItems.splice(index, 1)
}
