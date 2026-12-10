import { defineComponent, h, type PropType } from '@vue/runtime-core'
import { ICON_SVGS, type BuiltinIconName } from './icons'

export type IconName = BuiltinIconName

export interface SvgIcon {
  readonly id: number
  readonly width: number
  readonly height: number
}

type NativeBridge = {
  parseSvg?(data: string): string
}

const parsed = new Map<string, SvgIcon>()

function bridge(): NativeBridge | undefined {
  return (globalThis as { __vuedrawNative?: NativeBridge }).__vuedrawNative
}

/** Parse an SVG document once on the host. Safe to call repeatedly with the same string. */
export function parseSvg(data: string | Uint8Array): SvgIcon {
  const source = typeof data === 'string' ? data : new TextDecoder().decode(data)
  const cached = parsed.get(source)
  if (cached) return cached
  const native = bridge()?.parseSvg
  if (!native) {
    throw new Error('parseSvg requires the VueDraw native host')
  }
  const result = JSON.parse(native(source)) as { id: number; width: number; height: number }
  const icon: SvgIcon = { id: result.id, width: result.width, height: result.height }
  parsed.set(source, icon)
  return icon
}

/** parseSvg for SVGs that are part of the program: panics (throws) on error. */
export function mustParseSvg(data: string | Uint8Array): SvgIcon {
  return parseSvg(data)
}

const builtins = new Map<IconName, SvgIcon>()

function builtin(name: IconName): SvgIcon {
  let icon = builtins.get(name)
  if (icon) return icon
  const source = ICON_SVGS[name]
  if (!source) {
    throw new Error(`unknown icon: ${name}`)
  }
  icon = parseSvg(source)
  builtins.set(name, icon)
  return icon
}

function resolveSrc(src: SvgIcon | IconName | ''): SvgIcon | null {
  if (src === '' || src == null) return null
  if (typeof src === 'string') return builtin(src)
  return src
}

/**
 * Renders a parsed SVG (or builtin Lucide name) as a tinted icon.
 * The host rasterizes at device pixels into an alpha mask and tints with `color`.
 */
export const Icon = defineComponent({
  name: 'VueDrawIcon',
  inheritAttrs: false,
  props: {
    /** Parsed SVG from parseSvg, or a builtin IconName. */
    src: { type: [Object, String] as PropType<SvgIcon | IconName | ''>, default: '' },
    /** Builtin name; used when `src` is empty (ToolbarButton passes `name`). */
    name: { type: String as PropType<IconName | ''>, default: '' },
    size: { type: Number, default: 16 },
    color: { type: String, default: '#374151' },
  },
  setup(props, { attrs }) {
    return () => {
      const icon = resolveSrc(props.src || props.name)
      if (!icon) return h('view', { ...attrs, style: { width: props.size, height: props.size, flexShrink: 0 } })
      return h('icon', {
        ...attrs,
        src: String(icon.id),
        style: {
          width: props.size,
          height: props.size,
          color: props.color,
          flexShrink: 0,
        },
      })
    }
  },
})
