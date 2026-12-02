import type {
  Caret,
  ClipRect,
  HostElement,
  HostNode,
  LayoutBox,
  Length,
  LayoutEvent,
  RenderCommand,
  RenderFrame,
  RenderHost,
  Size,
  Style,
  TextMetrics,
} from '@vuedraw/renderer-interface'
import { resolveScrollbar } from './scrollbar'
import { resolveStyle } from './styles'

interface Edges {
  top: number
  right: number
  bottom: number
  left: number
}

function resolveLength(value: Length | undefined, available: number): number | undefined {
  if (typeof value === 'number') return value
  if (typeof value !== 'string') return undefined
  const number = Number.parseFloat(value)
  if (value.endsWith('%')) return available * number / 100
  return number
}

function getEdges(style: Style): Edges {
  const padding = style.padding ?? 0
  return {
    top: style.paddingTop ?? padding,
    right: style.paddingRight ?? padding,
    bottom: style.paddingBottom ?? padding,
    left: style.paddingLeft ?? padding,
  }
}

function elementChildren(element: HostElement): HostElement[] {
  return element.children.filter((child): child is HostElement => child.kind === 'element')
}

function getText(node: HostNode): string {
  if (node.kind === 'text') return node.text
  if (node.kind === 'comment') return ''
  return node.children.map(getText).join('')
}

function isTextElement(element: HostElement): boolean {
  return element.type === 'text' || element.type === 'button' || element.type === 'input'
}

function inputText(element: HostElement): string {
  const value = typeof element.props.value === 'string' ? element.props.value : ''
  if (value) return value
  return typeof element.props.placeholder === 'string' ? element.props.placeholder : ''
}

function elementText(element: HostElement): string {
  return element.type === 'input' ? inputText(element) : getText(element)
}

const textMeasurements = new WeakMap<RenderHost, Map<string, TextMetrics>>()

function measureText(value: string, style: Style, host: RenderHost): TextMetrics {
  let cache = textMeasurements.get(host)
  if (!cache) {
    cache = new Map()
    textMeasurements.set(host, cache)
  }
  const key = JSON.stringify([value, style.fontSize ?? 16, style.fontWeight ?? 400])
  const cached = cache.get(key)
  if (cached) return cached
  const metrics = host.measureText(value, style)
  if (cache.size >= 8192) cache.clear()
  cache.set(key, metrics)
  return metrics
}

function measureElement(
  element: HostElement,
  availableWidth: number,
  availableHeight: number,
  host: RenderHost,
): Size {
  const style = resolveStyle(element)
  const edges = getEdges(style)
  const horizontal = edges.left + edges.right
  const vertical = edges.top + edges.bottom
  let contentWidth = 0
  let contentHeight = 0

  if (isTextElement(element)) {
    const metrics = measureText(elementText(element), style, host)
    contentWidth = metrics.width
    contentHeight = metrics.height
  } else {
    const children = elementChildren(element)
    const sizes = children.map((child) => measureElement(child, availableWidth - horizontal, availableHeight - vertical, host))
    const gap = style.gap ?? 0
    const totalGap = Math.max(0, children.length - 1) * gap

    if (style.flexDirection === 'row') {
      contentWidth = sizes.reduce((total, size) => total + size.width, 0) + totalGap
      contentHeight = Math.max(0, ...sizes.map((size) => size.height))
    } else {
      contentWidth = Math.max(0, ...sizes.map((size) => size.width))
      contentHeight = sizes.reduce((total, size) => total + size.height, 0) + totalGap
    }
  }

  return {
    width: resolveLength(style.width, availableWidth) ?? contentWidth + horizontal,
    height: resolveLength(style.height, availableHeight) ?? contentHeight + vertical,
  }
}

function layoutElement(
  element: HostElement,
  x: number,
  y: number,
  availableWidth: number,
  availableHeight: number,
  host: RenderHost,
  sizeOverride?: Size,
): LayoutBox {
  const style = resolveStyle(element)
  const size = sizeOverride ?? measureElement(element, availableWidth, availableHeight, host)
  const edges = getEdges(style)
  const box: LayoutBox = {
    source: element,
    x,
    y,
    width: size.width,
    height: size.height,
    style,
    scrollTop: 0,
    maxScrollY: 0,
    scrollbar: null,
    children: [],
  }

  if (isTextElement(element)) return box

  const children = elementChildren(element)
  const innerWidth = Math.max(0, size.width - edges.left - edges.right)
  const innerHeight = Math.max(0, size.height - edges.top - edges.bottom)
  const sizes = children.map((child) => measureElement(child, innerWidth, innerHeight, host))
  const gap = style.gap ?? 0
  const isRow = style.flexDirection === 'row'
  let occupiedMain = sizes.reduce((total, childSize) => total + (isRow ? childSize.width : childSize.height), 0)
    + Math.max(0, children.length - 1) * gap
  let freeMain = Math.max(0, (isRow ? innerWidth : innerHeight) - occupiedMain)
  const innerMain = isRow ? innerWidth : innerHeight
  if (occupiedMain > innerMain && !(style.overflowY === 'scroll' && !isRow)) {
    const weights = children.map((child, index) => {
      const childSize = sizes[index]
      const base = childSize ? (isRow ? childSize.width : childSize.height) : 0
      return base * Math.max(0, resolveStyle(child).flexShrink ?? 1)
    })
    const totalWeight = weights.reduce((total, weight) => total + weight, 0)
    const overflow = occupiedMain - innerMain
    if (totalWeight > 0) {
      children.forEach((child, index) => {
        const childSize = sizes[index]
        if (!childSize) return
        const base = isRow ? childSize.width : childSize.height
        const shrunk = Math.max(0, base - overflow * (weights[index] ?? 0) / totalWeight)
        if (isRow) childSize.width = shrunk
        else childSize.height = shrunk
      })
      occupiedMain = sizes.reduce((total, childSize) => total + (isRow ? childSize.width : childSize.height), 0)
        + Math.max(0, children.length - 1) * gap
    }
    freeMain = Math.max(0, innerMain - occupiedMain)
  }
  const totalGrow = children.reduce((total, child) => total + Math.max(0, resolveStyle(child).flexGrow ?? 0), 0)
  if (totalGrow > 0 && freeMain > 0) {
    children.forEach((child, index) => {
      const childSize = sizes[index]
      if (!childSize) return
      const grow = Math.max(0, resolveStyle(child).flexGrow ?? 0)
      const growth = freeMain * grow / totalGrow
      if (isRow) childSize.width += growth
      else childSize.height += growth
      occupiedMain += growth
    })
    freeMain = Math.max(0, (isRow ? innerWidth : innerHeight) - occupiedMain)
  }
  if (style.overflowY === 'scroll') {
    const contentHeight = isRow ? Math.max(0, ...sizes.map((size) => size.height)) : occupiedMain
    box.maxScrollY = Math.max(0, contentHeight - innerHeight)
    const requested = typeof element.props.scrollTop === 'number' && Number.isFinite(element.props.scrollTop)
      ? element.props.scrollTop
      : 0
    box.scrollTop = Math.min(Math.max(0, requested), box.maxScrollY)
  }
  box.scrollbar = resolveScrollbar(box)
  const justifyOffset = style.justifyContent === 'center'
    ? freeMain / 2
    : style.justifyContent === 'flex-end' ? freeMain : 0
  let mainOffset = justifyOffset

  children.forEach((child, index) => {
    const childSize = sizes[index]
    if (!childSize) return
    const freeCross = isRow ? innerHeight - childSize.height : innerWidth - childSize.width
    const crossOffset = style.alignItems === 'center'
      ? freeCross / 2
      : style.alignItems === 'flex-end' ? freeCross : 0
    const childX = x + edges.left + (isRow ? mainOffset : crossOffset)
    const childY = y + edges.top + (isRow ? crossOffset : mainOffset) - box.scrollTop
    box.children.push(layoutElement(child, childX, childY, innerWidth, innerHeight, host, childSize))
    mainOffset += (isRow ? childSize.width : childSize.height) + gap
  })

  return box
}

function inputCaret(box: LayoutBox, host: RenderHost): Caret {
  const edges = getEdges(box.style)
  const value = typeof box.source.props.value === 'string' ? box.source.props.value : ''
  const cursor = typeof box.source.props.cursor === 'number' ? box.source.props.cursor : value.length
  return {
    x: box.x + edges.left + measureText(value.slice(0, cursor), box.style, host).width,
    y: box.y + edges.top,
    height: measureText(value, box.style, host).height,
    fontSize: box.style.fontSize ?? 16,
  }
}

function runeWidth(char: string, style: Style, host: RenderHost): number {
  return measureText(char, style, host).width
}

function inputDisplay(box: LayoutBox, host: RenderHost): { text: string; x: number; clip: ClipRect; offset: number } {
  const edges = getEdges(box.style)
  const contentWidth = Math.max(0, box.width - edges.left - edges.right)
  const clip: ClipRect = { x: box.x + edges.left, y: box.y, width: contentWidth, height: box.height }
  const originX = box.x + edges.left
  const full = elementText(box.source)
  const total = measureText(full, box.style, host).width
  if (total <= contentWidth) return { text: full, x: originX, clip, offset: 0 }

  const value = typeof box.source.props.value === 'string' ? box.source.props.value : ''
  const cursor = typeof box.source.props.cursor === 'number' ? box.source.props.cursor : value.length
  const caretWidth = measureText(value.slice(0, cursor), box.style, host).width
  const maxOffset = total - contentWidth
  let offset = Math.min(Math.max(caretWidth - contentWidth + 2, 0), maxOffset)
  if (caretWidth < offset) offset = Math.max(0, caretWidth - 2)

  let accumulated = 0
  let windowStart = 0
  let startIndex = -1
  let endIndex = 0
  let index = 0
  for (const char of full) {
    const width = runeWidth(char, box.style, host)
    if (accumulated + width > offset && accumulated < offset + contentWidth) {
      if (startIndex < 0) {
        startIndex = index
        windowStart = accumulated
      }
      endIndex = index + char.length
    }
    accumulated += width
    index += char.length
    if (accumulated >= offset + contentWidth) break
  }
  const text = startIndex < 0 ? '' : full.slice(startIndex, endIndex)
  return { text, x: originX - (windowStart - offset), clip, offset }
}

function intersectClip(parent: ClipRect | null | undefined, clip: ClipRect): ClipRect | null {
  if (parent === null) return null
  if (!parent) return clip
  const left = Math.max(parent.x, clip.x)
  const top = Math.max(parent.y, clip.y)
  const right = Math.min(parent.x + parent.width, clip.x + clip.width)
  const bottom = Math.min(parent.y + parent.height, clip.y + clip.height)
  if (right <= left || bottom <= top) return null
  return { x: left, y: top, width: right - left, height: bottom - top }
}

function clipped<T extends RenderCommand>(command: T, clip: ClipRect | null | undefined): T | null {
  if (clip === null) return null
  if (clip) command.clip = clip
  return command
}

function createCommands(
  box: LayoutBox,
  host: RenderHost,
  focusedElement: HostElement | null,
  parentClip?: ClipRect | null,
): RenderCommand[] {
  const commands: RenderCommand[] = []
  const { style } = box
  if (parentClip === null) return commands

  if (style.backgroundColor) {
    const backgroundClip = parentClip === undefined
      ? undefined
      : intersectClip(parentClip, { x: box.x, y: box.y, width: box.width, height: box.height })
    const command = clipped({
      kind: 'rect',
      x: box.x,
      y: box.y,
      width: box.width,
      height: box.height,
      color: style.backgroundColor,
      radius: style.borderRadius ?? 0,
    }, backgroundClip)
    if (command) commands.push(command)
  }

  if (isTextElement(box.source)) {
    const edges = getEdges(style)
    const fontSize = style.fontSize ?? 16
    const value = box.source.type === 'input' && typeof box.source.props.value === 'string'
      ? box.source.props.value
      : ''
    const textColor = box.source.type === 'input' && !value
      ? '#9ca3af'
      : style.color ?? '#111827'
    const display = box.source.type === 'input'
      ? inputDisplay(box, host)
      : {
        text: elementText(box.source),
        x: box.x + edges.left,
        clip: { x: box.x, y: box.y, width: box.width, height: box.height },
        offset: 0,
      }
    const textClip = intersectClip(parentClip, display.clip)
    const textCommand = clipped({
      kind: 'text',
      text: display.text,
      x: display.x,
      y: box.y + edges.top + fontSize,
      color: textColor,
      fontSize,
      fontWeight: style.fontWeight ?? 400,
      clip: display.clip,
    }, textClip)
    if (textCommand) commands.push(textCommand)
    if (box.source === focusedElement && box.source.type === 'input') {
      const caret = inputCaret(box, host)
      const caretCommand = clipped({
        kind: 'rect',
        x: caret.x - display.offset,
        y: caret.y,
        width: 1,
        height: caret.height,
        color: style.color ?? '#111827',
        radius: 0,
        clip: display.clip,
      }, textClip)
      if (caretCommand) commands.push(caretCommand)
    }
  }

  const childClip = style.overflowY === 'scroll'
    ? intersectClip(parentClip, { x: box.x, y: box.y, width: box.width, height: box.height })
    : parentClip
  box.children.forEach((child) => commands.push(...createCommands(child, host, focusedElement, childClip)))

  if (box.scrollbar) {
    const scrollbar = box.scrollbar
    const command = clipped({
      kind: 'rect',
      x: scrollbar.x,
      y: scrollbar.thumbY,
      width: scrollbar.width,
      height: scrollbar.thumbHeight,
      color: '#94a3b8',
      radius: scrollbar.width / 2,
    }, parentClip)
    if (command) commands.push(command)
  }
  return commands
}

function findBox(boxes: LayoutBox[], element: HostElement): LayoutBox | null {
  for (const box of boxes) {
    if (box.source === element) return box
    const found = findBox(box.children, element)
    if (found) return found
  }
  return null
}

function emitLayout(box: LayoutBox): void {
  const handler = box.source.props.onLayout
  if (handler) {
    const event: LayoutEvent = {
      x: box.x,
      y: box.y,
      width: box.width,
      height: box.height,
      scrollTop: box.scrollTop,
      maxScrollY: box.maxScrollY,
    }
    if (Array.isArray(handler)) {
      handler.forEach((item) => {
        if (typeof item === 'function') item(event)
      })
    } else if (typeof handler === 'function') {
      handler(event)
    }
  }
  box.children.forEach(emitLayout)
}

export function createFrame(
  root: HostElement,
  host: RenderHost,
  focusedElement: HostElement | null = null,
): RenderFrame {
  const viewport = host.getViewport()
  const boxes = elementChildren(root).map((child) => (
    layoutElement(child, 0, 0, viewport.width, viewport.height, host)
  ))
  boxes.forEach(emitLayout)

  let caret: Caret | null = null
  if (focusedElement && focusedElement.type === 'input') {
    const box = findBox(boxes, focusedElement)
    if (box) caret = inputCaret(box, host)
  }

  return {
    viewport,
    boxes,
    commands: boxes.flatMap((box) => createCommands(box, host, focusedElement)),
    caret,
  }
}
