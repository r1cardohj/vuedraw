import { defineComponent, h } from '@vue/runtime-core'
import { Canvas, type CanvasContext2D } from './canvas'

/** Strokes a round-cap check polyline in logical checkbox pixels. */
export function drawCheckMark(ctx: CanvasContext2D, size: number): void {
  ctx.strokeStyle = '#ffffff'
  ctx.lineWidth = Math.max(1.5, size * 0.12)
  ctx.lineCap = 'round'
  ctx.lineJoin = 'round'
  ctx.beginPath()
  ctx.moveTo(size * 0.22, size * 0.52)
  ctx.lineTo(size * 0.42, size * 0.72)
  ctx.lineTo(size * 0.78, size * 0.28)
  ctx.stroke()
}

/**
 * js/wasm's Canvas2D presenter still omits image/canvas paint, so a Canvas
 * checkmark would be blank there. Prefer the Unicode glyph on that host so
 * docs demos keep a visible mark; desktop uses the vector stroke.
 */
function useVectorCheck(): boolean {
  const bridge = (globalThis as { __vuedrawNative?: { platform?: string } }).__vuedrawNative
  return bridge?.platform !== 'js'
}

export const CheckBox = defineComponent({
  name: 'CheckBox',
  inheritAttrs: false,
  props: {
    checked: { type: Boolean, default: false },
    disabled: { type: Boolean, default: false },
    size: { type: Number, default: 16 },
  },
  emits: ['update:checked', 'change'],
  setup(props, { attrs, emit }) {
    function toggle(): void {
      if (props.disabled) return
      emit('update:checked', !props.checked)
      emit('change', !props.checked)
    }
    return () => {
      const size = props.size
      const radius = Math.max(2, Math.round(size / 4))
      const box = {
        width: size,
        height: size,
        borderRadius: radius,
        flexShrink: 0,
        justifyContent: 'center',
        alignItems: 'center',
        backgroundColor: props.checked ? '#007aff' : '#d0d7de',
        padding: props.checked ? 0 : 1,
      }
      const fill = props.checked
        ? useVectorCheck()
          ? [h(Canvas, {
              width: size,
              height: size,
              draw: (ctx: CanvasContext2D) => drawCheckMark(ctx, size),
            })]
          : [h('text', { selectable: false, style: { color: '#ffffff', fontSize: size * 0.75, fontWeight: 700 } }, '✓')]
        : [h('view', { style: { width: '100%', height: '100%', backgroundColor: '#ffffff', borderRadius: radius - 1 } })]
      const style = typeof attrs.style === 'object' && attrs.style !== null && !Array.isArray(attrs.style)
        ? { ...box, ...(attrs.style as Record<string, unknown>) }
        : box
      const click = (event: unknown): void => {
        if (props.disabled) return
        ;(attrs.onClick as ((e: unknown) => void) | undefined)?.(event)
        toggle()
      }
      return h('view', { ...attrs, style, onClick: click }, fill)
    }
  },
})
