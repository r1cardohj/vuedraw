import { defineComponent, h, ref, watch, type PropType, type VNode } from '@vue/runtime-core'
import { usePresence } from '@vuedraw/core'
import { glass } from './glass'
import { dismissToast, removeToast, toastItems, type ToastItem, type ToastKind } from './overlays'

const kindColor: Record<ToastKind, string> = {
  info: glass.blue,
  success: glass.green,
  warning: '#FF9F0A',
  error: '#FF453A',
}

const toastSpacing = 8

const ToastView = defineComponent({
  name: 'VueDrawToast',
  props: {
    item: { type: Object as PropType<ToastItem>, required: true },
  },
  setup(props) {
    const { present, stage, settle } = usePresence(() => !props.item.leaving)
    const natural = ref(0)
    watch(present, (mounted) => {
      if (!mounted) removeToast(props.item.id)
    })
    return (): VNode | null => {
      if (!present.value) return null
      const shown = stage.value === 'shown'
      return h('view', {
        style: {
          overflowY: 'hidden',
          height: shown ? natural.value + toastSpacing : 0,
          transition: 'height 220ms cubic-bezier(0.32, 0.72, 0, 1)',
        },
        onTransitionEnd: settle,
      }, [
        h('view', {
          style: {
            flexDirection: 'row',
            alignItems: 'center',
            flexShrink: 0,
            gap: 8,
            paddingTop: 9,
            paddingBottom: 9,
            paddingLeft: 14,
            paddingRight: 14,
            marginBottom: toastSpacing,
            borderRadius: 12,
            backgroundColor: '#FFFFFFD9',
            borderWidth: 1,
            borderColor: '#FFFFFF99',
            boxShadow: '0 4px 14px #00000022',
            opacity: shown ? 1 : 0,
            transform: shown ? 'translateY(0px)' : 'translateY(-16px)',
            transition: 'transform 220ms cubic-bezier(0.32, 0.72, 0, 1), opacity 180ms ease-out',
          },
          onClick: () => dismissToast(props.item.id),
          onLayout: (event: { height: number }) => { natural.value = event.height },
        }, [
          h('view', { style: { width: 8, height: 8, borderRadius: 4, backgroundColor: kindColor[props.item.kind] } }),
          h('text', { style: { fontSize: 13, color: glass.label } }, props.item.message),
        ]),
      ])
    }
  },
})

export const ToastHost = defineComponent({
  name: 'VueDrawToastHost',
  setup() {
    return (): VNode => h('view', {
      style: {
        position: 'absolute',
        top: 12,
        left: 0,
        right: 0,
        alignItems: 'center',
        zIndex: 100,
      },
    }, toastItems.map((item) => h(ToastView, { key: item.id, item })))
  },
})
