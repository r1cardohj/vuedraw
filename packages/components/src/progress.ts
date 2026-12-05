import { defineComponent, h, onScopeDispose, ref, watch } from '@vue/runtime-core'
import { tween, linear, type AnimationHandle } from '@vuedraw/core'
import { glass } from './glass'

export const Progress = defineComponent({
  name: 'Progress',
  props: {
    value: { type: Number, default: 0 },
    indeterminate: { type: Boolean, default: false },
  },
  setup(props) {
    const trackW = ref(0)
    const pos = ref(0)
    let stop = false
    let handle: AnimationHandle | null = null

    const loop = () => {
      if (stop || !props.indeterminate) return
      const fill = trackW.value * 0.3
      handle = tween({
        from: -fill,
        to: trackW.value,
        duration: 1200,
        ease: linear,
        onUpdate: (v) => { pos.value = v },
      })
      handle.finished.then(loop)
    }
    watch(() => props.indeterminate, (on) => {
      handle?.cancel()
      if (on) loop()
    }, { immediate: true })
    onScopeDispose(() => {
      stop = true
      handle?.cancel()
    })

    return () => {
      const fraction = Math.min(1, Math.max(0, props.value))
      return h('view', {
        style: {
          width: '100%',
          height: 6,
          borderRadius: 3,
          backgroundColor: glass.track,
          overflowY: 'hidden',
        },
        onLayout: (event: { width: number }) => { trackW.value = event.width },
      }, [
        h('view', {
          style: {
            width: props.indeterminate ? '30%' : `${fraction * 100}%`,
            height: 6,
            borderRadius: 3,
            backgroundColor: glass.blue,
            transition: props.indeterminate ? undefined : 'width 200ms ease-out',
            transform: props.indeterminate ? `translate(${pos.value}px, 0px)` : undefined,
          },
        }),
      ])
    }
  },
})