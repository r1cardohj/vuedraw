import { defineComponent, h } from '@vue/runtime-core'
import { invoke } from '@vuedraw/native'

export function safeToOpen(url: string): boolean {
  return /^(https?|mailto):/i.test(url)
}

export function openURL(url: string): void {
  if (!safeToOpen(url)) return
  invoke('os.openURL', { url }).catch(() => {})
}

export const Link = defineComponent({
  name: 'Link',
  inheritAttrs: false,
  props: {
    href: { type: String, default: '' },
  },
  setup(props, { attrs, slots }) {
    return () => {
      const nodes = slots.default?.() ?? []
      const label = nodes.map((n) => (typeof n.children === 'string' ? n.children : '')).join('')
      const style = typeof attrs.style === 'object' && attrs.style !== null && !Array.isArray(attrs.style)
        ? { color: '#0969da', ...(attrs.style as Record<string, unknown>) }
        : { color: '#0969da' }
      return h('text', {
        ...attrs,
        style,
        spans: JSON.stringify([{ end: Array.from(label).length, color: '#0969da', url: props.href }]),
        onClick: () => openURL(props.href),
      }, label)
    }
  },
})
