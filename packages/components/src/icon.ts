import { defineComponent, h, type PropType } from '@vue/runtime-core'
import { Canvas, type CanvasContext2D } from './canvas'

export type IconName =
  | 'bold'
  | 'italic'
  | 'underline'
  | 'strikethrough'
  | 'code'
  | 'link'
  | 'heading'
  | 'quote'
  | 'list'
  | 'ordered-list'
  | 'task'
  | 'image'
  | 'table'
  | 'search'
  | 'close'
  | 'check'
  | 'plus'
  | 'minus'
  | 'undo'
  | 'redo'
  | 'chevron-down'
  | 'chevron-right'
  | 'more'

/** A path string in a 24×24 viewBox, or a [cx, cy, radius] circle. */
type IconPart = string | readonly [number, number, number]

// Stroke-only paths in a 24×24 viewBox. Commands are limited to the subset
// the tiny parser below understands: M, L, H, V, C, Q, Z and relative forms.
const ICONS: Record<IconName, readonly IconPart[]> = {
  bold: [
    'M7 4h7C16.2 4 18 5.8 18 8C18 10.2 16.2 12 14 12H7Z',
    'M7 12h8C17.2 12 19 13.8 19 16C19 18.2 17.2 20 15 20H7Z',
  ],
  italic: ['M19 4h-9', 'M14 20H5', 'M15 4 9 20'],
  underline: ['M6 4v6C6 13.3 8.7 16 12 16C15.3 16 18 13.3 18 10V4', 'M4 20h16'],
  strikethrough: [
    'M16 4H9.5C7.6 4 6 5.6 6 7.5c0 1.5 1 2.7 2.5 3.5',
    'M4 12h16',
    'M8.5 13C7 13.8 6 15 6 16.5 6 18.4 7.6 20 9.5 20H16',
  ],
  code: ['m16 18 6-6-6-6', 'M8 6 2 12l6 6'],
  link: [
    'M10.5 7.5 13 5C14.9 3.1 18 3.1 19.9 5C21.8 6.9 21.8 10 19.9 11.9L15.5 16.3',
    'M13.5 16.5 11 19C9.1 20.9 6 20.9 4.1 19C2.2 17.1 2.2 14 4.1 12.1L8.5 7.7',
    'M9.5 14.5 14.5 9.5',
  ],
  heading: ['M6 4v16', 'M18 4v16', 'M6 12h12'],
  quote: [
    'M9 6H6.5C5.1 6 4 7.1 4 8.5v3C4 12.9 5.1 14 6.5 14H8c0 2-1 3-3 3',
    'M20 6h-2.5C16.1 6 15 7.1 15 8.5v3c0 1.4 1.1 2.5 2.5 2.5H19c0 2-1 3-3 3',
  ],
  list: ['M8 6h13', 'M8 12h13', 'M8 18h13', [3.5, 6, 1], [3.5, 12, 1], [3.5, 18, 1]],
  'ordered-list': [
    'M10 6h11',
    'M10 12h11',
    'M10 18h11',
    'M4 6h1v4',
    'M4 10h2',
    'M6 18H4c0-1 2-2 2-3c0-1-1-1.5-2-1',
  ],
  task: [
    'M3 6l2 2 4-4',
    'M3 13l2 2 4-4',
    'M3 20l2 2 4-4',
    'M13 7h8',
    'M13 14h8',
    'M13 21h8',
  ],
  image: [
    'M4 3h16c1.1 0 2 .9 2 2v14c0 1.1-.9 2-2 2H4c-1.1 0-2-.9-2-2V5c0-1.1.9-2 2-2z',
    'M22 15l-5-5L2 21',
    [8.5, 8.5, 1.5],
  ],
  table: ['M3 4h18v16H3z', 'M3 10h18', 'M3 15h18', 'M9 4v16', 'M15 4v16'],
  search: [[11, 11, 7], 'M20.5 20.5 16 16'],
  close: ['M18 6 6 18', 'M6 6l12 12'],
  check: ['M20 6 9 17l-5-5'],
  plus: ['M12 5v14', 'M5 12h14'],
  minus: ['M5 12h14'],
  undo: ['M9 14 4 9l5-5', 'M4 9h10.5C17.5 9 20 11.5 20 14.5C20 17.5 17.5 20 14.5 20H11'],
  redo: ['M15 14l5-5-5-5', 'M20 9H9.5C6.5 9 4 11.5 4 14.5C4 17.5 6.5 20 9.5 20H13'],
  'chevron-down': ['m6 9 6 6 6-6'],
  'chevron-right': ['m9 18 6-6-6-6'],
  more: [[5, 12, 1.25], [12, 12, 1.25], [19, 12, 1.25]],
}

const TOKEN = /([MmLlHhVvCcQqZz])|([-+]?(?:\d*\.\d+|\d+\.?)(?:[eE][-+]?\d+)?)/g

/** Draws one path string into the context, in the path's own 24-unit space. */
function drawPath(ctx: CanvasContext2D, data: string): void {
  const tokens = data.match(TOKEN) ?? []
  let i = 0
  let command = ''
  let x = 0
  let y = 0
  let startX = 0
  let startY = 0
  while (i < tokens.length) {
    const token = tokens[i]!
    if (/^[A-Za-z]$/.test(token)) {
      command = token
      i += 1
    } else if (command === '') {
      break
    }
    const upper = command.toUpperCase()
    if (upper === 'Z') {
      ctx.closePath()
      x = startX
      y = startY
      command = ''
      continue
    }
    const relative = command !== upper
    const ox = relative ? x : 0
    const oy = relative ? y : 0
    const read = (): number => Number(tokens[i++])
    switch (upper) {
      case 'M':
        x = ox + read()
        y = oy + read()
        ctx.moveTo(x, y)
        startX = x
        startY = y
        // Further coordinate pairs after a moveto are implicit linetos.
        command = relative ? 'l' : 'L'
        break
      case 'L':
        x = ox + read()
        y = oy + read()
        ctx.lineTo(x, y)
        break
      case 'H':
        x = ox + read()
        ctx.lineTo(x, y)
        break
      case 'V':
        y = oy + read()
        ctx.lineTo(x, y)
        break
      case 'C': {
        const cp1x = ox + read()
        const cp1y = oy + read()
        const cp2x = ox + read()
        const cp2y = oy + read()
        x = ox + read()
        y = oy + read()
        ctx.bezierCurveTo(cp1x, cp1y, cp2x, cp2y, x, y)
        break
      }
      case 'Q': {
        const cpx = ox + read()
        const cpy = oy + read()
        x = ox + read()
        y = oy + read()
        ctx.quadraticCurveTo(cpx, cpy, x, y)
        break
      }
      default:
        return
    }
  }
}

export const Icon = defineComponent({
  name: 'VueDrawIcon',
  inheritAttrs: false,
  props: {
    name: { type: String as PropType<IconName>, required: true },
    size: { type: Number, default: 16 },
    color: { type: String, default: '#374151' },
    /** Stroke width in 24-unit viewBox space, scaled with `size`. */
    strokeWidth: { type: Number, default: 1.75 },
  },
  setup(props, { attrs }) {
    const draw = (ctx: CanvasContext2D): void => {
      const parts = ICONS[props.name]
      if (!parts) return
      const scale = props.size / 24
      ctx.scale(scale, scale)
      ctx.strokeStyle = props.color
      ctx.lineWidth = props.strokeWidth
      ctx.lineCap = 'round'
      ctx.lineJoin = 'round'
      for (const part of parts) {
        ctx.beginPath()
        if (typeof part === 'string') drawPath(ctx, part)
        else ctx.arc(part[0], part[1], part[2], 0, Math.PI * 2)
        ctx.stroke()
      }
    }
    return () => h(Canvas, {
      ...attrs,
      width: props.size,
      height: props.size,
      draw,
    })
  },
})
