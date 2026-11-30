import type {
  HostElement,
  HostNode,
  LayoutBox,
  Length,
  RenderCommand,
  RenderFrame,
  RenderHost,
  Size,
  Style,
} from '@vuedraw/renderer-interface'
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
  return element.type === 'text' || element.type === 'button'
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
    const metrics = host.measureText(getText(element), style)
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
): LayoutBox {
  const style = resolveStyle(element)
  const size = measureElement(element, availableWidth, availableHeight, host)
  const edges = getEdges(style)
  const box: LayoutBox = {
    source: element,
    x,
    y,
    width: size.width,
    height: size.height,
    style,
    children: [],
  }

  if (isTextElement(element)) return box

  const children = elementChildren(element)
  const innerWidth = Math.max(0, size.width - edges.left - edges.right)
  const innerHeight = Math.max(0, size.height - edges.top - edges.bottom)
  const sizes = children.map((child) => measureElement(child, innerWidth, innerHeight, host))
  const gap = style.gap ?? 0
  const isRow = style.flexDirection === 'row'
  const occupiedMain = sizes.reduce((total, childSize) => total + (isRow ? childSize.width : childSize.height), 0)
    + Math.max(0, children.length - 1) * gap
  const freeMain = Math.max(0, (isRow ? innerWidth : innerHeight) - occupiedMain)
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
    const childY = y + edges.top + (isRow ? crossOffset : mainOffset)
    box.children.push(layoutElement(child, childX, childY, innerWidth, innerHeight, host))
    mainOffset += (isRow ? childSize.width : childSize.height) + gap
  })

  return box
}

function createCommands(box: LayoutBox): RenderCommand[] {
  const commands: RenderCommand[] = []
  const { style } = box

  if (style.backgroundColor) {
    commands.push({
      kind: 'rect',
      x: box.x,
      y: box.y,
      width: box.width,
      height: box.height,
      color: style.backgroundColor,
      radius: style.borderRadius ?? 0,
    })
  }

  if (isTextElement(box.source)) {
    const edges = getEdges(style)
    const fontSize = style.fontSize ?? 16
    commands.push({
      kind: 'text',
      text: getText(box.source),
      x: box.x + edges.left,
      y: box.y + edges.top + fontSize,
      color: style.color ?? '#111827',
      fontSize,
      fontWeight: style.fontWeight ?? 400,
    })
  }

  box.children.forEach((child) => commands.push(...createCommands(child)))
  return commands
}

export function createFrame(root: HostElement, host: RenderHost): RenderFrame {
  const viewport = host.getViewport()
  const boxes = elementChildren(root).map((child) => (
    layoutElement(child, 0, 0, viewport.width, viewport.height, host)
  ))

  return {
    viewport,
    boxes,
    commands: boxes.flatMap(createCommands),
  }
}
