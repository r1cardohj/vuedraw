import { defineComponent, h, onScopeDispose, ref, watch, type PropType, type VNode } from '@vue/runtime-core'
import { onKeydown, usePointer, usePresence } from '@vuedraw/core'
import { glass } from './glass'
import { registerOverlay, unregisterOverlay, useAnchor, type OverlayEntry, type Placement } from './popper'

const defaultDelay = 600
const gracePeriod = 400

let lastHiddenAt = 0
let hideActive: (() => void) | null = null

export const Tooltip = defineComponent({
  name: 'VueDrawTooltip',
  props: {
    text: { type: String, required: true },
    placement: { type: String as PropType<Placement>, default: 'top' },
    /** Milliseconds the pointer rests on the element before the tip shows. */
    delay: { type: Number, default: defaultDelay },
    disabled: { type: Boolean, default: false },
  },
  setup(props, { slots }) {
    const visible = ref(false)
    const anchor = useAnchor(() => visible.value)
    const { present, stage, settle } = usePresence(visible)
    const pointer = usePointer()
    let timer: ReturnType<typeof setTimeout> | null = null
    let suppressed = false
    let entry: OverlayEntry | null = null

    const cancel = (): void => {
      if (timer !== null) {
        clearTimeout(timer)
        timer = null
      }
    }

    const hide = (): void => {
      cancel()
      if (!visible.value) return
      visible.value = false
      lastHiddenAt = Date.now()
      if (hideActive === hide) hideActive = null
    }

    const show = (): void => {
      cancel()
      if (visible.value || props.disabled || props.text === '') return
      hideActive?.()
      hideActive = hide
      visible.value = true
    }

    const evaluate = (): void => {
      const id = anchor.anchorId.value
      const event = pointer.value
      if (!id || props.disabled) {
        hide()
        return
      }
      const inside = event.path.includes(id)
      if (event.type === 'pointerdown' && inside) {
        suppressed = true
        hide()
        return
      }
      if (!inside) {
        suppressed = false
        hide()
        return
      }
      if (suppressed || visible.value || timer !== null) return
      if (Date.now() - lastHiddenAt < gracePeriod) show()
      else timer = setTimeout(() => { timer = null; show() }, Math.max(0, props.delay))
    }

    watch([pointer, anchor.anchorId], evaluate)

    const stopKeys = onKeydown((event) => {
      if (event.key !== 'Escape' || !visible.value) return false
      suppressed = true
      hide()
      return true
    })

    const drop = (): void => {
      if (entry) {
        unregisterOverlay(entry.id)
        entry = null
      }
    }
    watch(present, (mounted) => { if (!mounted) drop() })
    onScopeDispose(() => {
      cancel()
      hide()
      stopKeys()
      drop()
    })

    return (): VNode => {
      if (present.value && anchor.rect.value) {
        const fields = {
          anchor: anchor.rect.value,
          anchorId: anchor.anchorId.value,
          options: { placement: props.placement, offset: 6 },
          content: () => h('text', { style: { fontSize: 11, color: glass.label } }, props.text),
          panelStyle: {
            borderRadius: 6,
            borderWidth: 1,
            borderColor: '#00000018',
            backgroundColor: '#F5F5F7FA',
            boxShadow: '0 2px 8px #00000026',
            paddingTop: 3,
            paddingBottom: 3,
            paddingLeft: 8,
            paddingRight: 8,
          },
          stage: stage.value === 'leave' ? 'leave' as const : stage.value === 'shown' ? 'shown' as const : 'enter' as const,
          interactive: false,
          catcher: false,
          onSettle: settle,
          onOutsidePress: null,
        }
        if (entry) Object.assign(entry, fields)
        else entry = registerOverlay(fields)
      } else {
        drop()
      }
      return h('view', { onLayout: anchor.update }, slots.default?.())
    }
  },
})