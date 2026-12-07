import { computed, defineComponent, h, onScopeDispose, ref, watch } from '@vue/runtime-core'
import { dragTo } from '@vuedraw/core'
import type { HostElement } from '@vuedraw/renderer-interface'
import { glass } from './glass'

const KNOB = 24

export const Slider = defineComponent({
  name: 'Slider',
  props: {
    modelValue: { type: Number, required: true },
    min: { type: Number, default: 0 },
    max: { type: Number, default: 1 },
  },
  emits: ['update:modelValue'],
  setup(props, { emit }) {
    const trackW = ref(0)
    const trackX = ref(0)
    const dragging = ref(false)
    const syncing = ref(false)
    const knobEl = ref<HostElement | null>(null)
    const travel = computed(() => Math.max(0, trackW.value - KNOB))
    const fraction = computed(() => {
      const span = props.max - props.min
      return span === 0 ? 0 : Math.min(1, Math.max(0, (props.modelValue - props.min) / span))
    })

    // Coalesce model updates to one animation frame so pointer moves keep the
    // cheap native ReposeDrag path; width/label patches otherwise force a full
    // layout on every WM_MOUSEMOVE and stall Windows presents.
    let pendingX: number | null = null
    let frame = 0
    const valueAt = (x: number) => props.min + (travel.value === 0 ? 0 : Math.min(1, Math.max(0, x / travel.value))) * (props.max - props.min)
    const flushPending = () => {
      frame = 0
      if (pendingX == null) return
      const x = pendingX
      pendingX = null
      emit('update:modelValue', valueAt(x))
    }
    const scheduleValue = (x: number) => {
      pendingX = x
      if (frame !== 0) return
      frame = requestAnimationFrame(flushPending)
    }
    const commitValue = (x: number) => {
      if (frame !== 0) {
        cancelAnimationFrame(frame)
        frame = 0
      }
      pendingX = null
      emit('update:modelValue', valueAt(x))
    }
    onScopeDispose(() => {
      if (frame !== 0) cancelAnimationFrame(frame)
    })

    const syncKnob = () => {
      const id = knobEl.value?.id
      if (id == null || dragging.value) return
      syncing.value = true
      dragTo(id, fraction.value * travel.value, 0)
    }
    watch([() => props.modelValue, travel], () => {
      if (!dragging.value && !syncing.value) syncKnob()
    })

    return () => h('view', {
      style: { width: '100%', height: 28, justifyContent: 'center' },
      onLayout: (event: { width: number, x: number }) => {
        trackW.value = event.width
        trackX.value = event.x
        syncKnob()
      },
    }, [
      h('view', {
        style: { width: '100%', height: 6, borderRadius: 3, backgroundColor: glass.track },
        onClick: (event: { x: number }) => {
          const f = trackW.value === 0 ? 0 : Math.min(1, Math.max(0, (event.x - trackX.value) / trackW.value))
          const id = knobEl.value?.id
          if (id != null && !dragging.value) {
            syncing.value = true
            dragTo(id, f * travel.value, 0)
          } else {
            emit('update:modelValue', props.min + f * (props.max - props.min))
          }
        },
      }, [
        h('view', {
          style: {
            width: `${fraction.value * 100}%`,
            height: 6,
            borderRadius: 3,
            backgroundColor: glass.blue,
            transition: dragging.value || syncing.value ? undefined : 'width 120ms ease-out',
          },
        }),
      ]),
      h('view', {
        ref: knobEl,
        style: {
          position: 'absolute',
          left: 0,
          top: 2,
          width: KNOB,
          height: KNOB,
        },
        drag: { axis: 'x', bounds: { minX: 0, maxX: travel.value, minY: 0, maxY: 0 }, duration: 300, bounce: 0 },
        onDragStart: () => { dragging.value = true },
        onDragMove: (event: { x: number }) => scheduleValue(event.x),
        onDragSettle: (event: { x: number }) => {
          commitValue(event.x)
          dragging.value = false
          syncing.value = false
        },
      }, [
        h('view', {
          style: {
            position: 'absolute',
            left: -2,
            top: 2,
            width: KNOB + 4,
            height: KNOB + 4,
            borderRadius: (KNOB + 4) / 2,
            backgroundColor: glass.shadow,
          },
        }),
        h('view', {
          style: { position: 'absolute', left: 0, top: 0, width: KNOB, height: KNOB, borderRadius: KNOB / 2, backgroundColor: glass.knob },
        }),
      ]),
    ])
  },
})