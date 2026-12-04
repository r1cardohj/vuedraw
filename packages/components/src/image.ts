import { defineComponent, h, ref, watch } from '@vue/runtime-core'
import { invoke } from '@vuedraw/native'

export const Image = defineComponent({
  name: 'Image',
  props: {
    src: { type: String, default: '' },
    alt: { type: String, default: '' },
    width: { type: Number, default: 0 },
    height: { type: Number, default: 0 },
    maxWidth: { type: Number, default: 0 },
  },
  setup(props) {
    const size = ref<{ width: number; height: number } | null>(null)
    let sequence = 0
    watch(() => props.src, (src) => {
      const id = ++sequence
      size.value = null
      if (!src) return
      invoke<{ width: number; height: number }>('image.load', { src }).then((s) => {
        if (id === sequence) size.value = s
      }).catch((reason: unknown) => {
        console.warn('image.load failed:', reason)
      })
    }, { immediate: true })
    return () => {
      if (!size.value) {
        return h('text', { style: { color: '#6b7280', wrap: true } }, props.alt || props.src)
      }
      let w = props.width || size.value.width
      let height = props.height || size.value.height
      if (props.maxWidth > 0 && w > props.maxWidth) {
        height = (height * props.maxWidth) / w
        w = props.maxWidth
      }
      return h('image', { src: props.src, style: { width: w, height, flexShrink: 0 } })
    }
  },
})
