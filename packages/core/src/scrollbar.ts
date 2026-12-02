import type { LayoutBox, Scrollbar } from '@vuedraw/renderer-interface'

export function resolveScrollbar(box: LayoutBox): Scrollbar | null {
  if (box.style.overflowY !== 'scroll' || box.maxScrollY <= 0) return null
  const width = Math.min(6, box.width)
  const hitWidth = Math.min(20, box.width)
  const thumbHeight = Math.min(box.height, Math.max(20, box.height * box.height / (box.height + box.maxScrollY)))
  return {
    x: box.x + box.width - width,
    y: box.y,
    width,
    height: box.height,
    hitX: box.x + box.width - hitWidth,
    hitWidth,
    thumbY: box.y + (box.height - thumbHeight) * box.scrollTop / box.maxScrollY,
    thumbHeight,
  }
}

export function scrollbarContains(scrollbar: Scrollbar, x: number, y: number): boolean {
  return x >= scrollbar.hitX && x <= scrollbar.hitX + scrollbar.hitWidth
    && y >= scrollbar.y && y <= scrollbar.y + scrollbar.height
}
