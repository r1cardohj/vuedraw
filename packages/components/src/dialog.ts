import { defineComponent, h, type VNode } from '@vue/runtime-core'
import { usePresence } from '@vuedraw/core'
import { glass } from './glass'

export const Dialog = defineComponent({
  name: 'VueDrawDialog',
  props: {
    modelValue: { type: Boolean, default: false },
    title: { type: String, default: '' },
    message: { type: String, default: '' },
    confirmText: { type: String, default: 'OK' },
    cancelText: { type: String, default: 'Cancel' },
  },
  emits: {
    'update:modelValue': (_value: boolean) => true,
    confirm: () => true,
    cancel: () => true,
  },
  setup(props, { emit }) {
    const { present, stage, settle } = usePresence(() => props.modelValue)
    const close = () => emit('update:modelValue', false)
    const keyDown = (event: { key: string }, action?: () => void) => {
      if (event.key === 'Escape') {
        emit('cancel')
        close()
      } else if (action && (event.key === 'Enter' || event.key === ' ' || event.key === 'Spacebar')) {
        action()
      }
    }
    // Keep a flex `view` chrome (not host `button`): buttons are text leaves, so
    // alignItems/justifyContent never center a label, and default white ink made
    // Cancel invisible. Focusable + role=button preserve keyboard/AT without
    // that paint path.
    const button = (label: string, background: string, color: string, onClick: () => void): VNode =>
      h('view', {
        focusable: true,
        accessibility: { role: 'button', label },
        style: {
          flexGrow: 1,
          height: 30,
          borderRadius: 8,
          backgroundColor: background,
          alignItems: 'center',
          justifyContent: 'center',
        },
        onClick,
        onKeydown: (event: { key: string }) => { keyDown(event, onClick) },
      }, [h('text', { style: { fontSize: 13, fontWeight: 600, color } }, label)])
    return (): VNode | null => {
      if (!present.value) return null
      const shown = stage.value === 'shown'
      return h('view', {
        style: { position: 'absolute', top: 0, left: 0, right: 0, bottom: 0, zIndex: 90 },
      }, [
        h('view', {
          style: {
            position: 'absolute',
            top: 0,
            left: 0,
            right: 0,
            bottom: 0,
            backgroundColor: '#00000040',
            opacity: shown ? 1 : 0,
            transition: 'opacity 200ms ease-out',
            zIndex: 90,
          },
          onClick: () => {
            emit('cancel')
            close()
          },
        }),
        h('view', {
          style: {
            position: 'absolute',
            top: 0,
            left: 0,
            right: 0,
            bottom: 0,
            alignItems: 'center',
            justifyContent: 'center',
            zIndex: 91,
            pointerEvents: 'none',
          },
        }, [
          h('view', {
            focusable: true,
            tabStop: false,
            accessibility: {
              role: 'dialog',
              label: props.title,
              description: props.message,
            },
            onKeydown: (event: { key: string }) => { keyDown(event) },
            style: {
              pointerEvents: 'auto',
              width: 300,
              borderRadius: 16,
              // Opaque: no backdrop blur, so #…F2 glass let Slider tracks bleed through
              // and left ClearType without an opaque ancestor (gappy / missing labels).
              backgroundColor: '#F5F5F7',
              borderWidth: 1,
              borderColor: '#FFFFFF80',
              boxShadow: '0 12px 40px #00000040',
              paddingTop: 20,
              paddingBottom: 16,
              paddingLeft: 20,
              paddingRight: 20,
              gap: 12,
              alignItems: 'center',
              opacity: shown ? 1 : 0,
              // translateY only: scale() re-lays out the subtree and remasures
              // FontSize every frame (internal/ui scaleStyle), so flex-centered
              // button labels jitter through the enter interpolation.
              transform: shown ? 'translateY(0px)' : 'translateY(12px)',
              transition: 'transform 240ms cubic-bezier(0.32, 0.72, 0, 1), opacity 180ms ease-out',
            },
            onTransitionEnd: settle,
          }, [
            props.title === '' ? null : h('text', { style: { fontSize: 15, fontWeight: 700, color: glass.label, textAlign: 'center' } }, props.title),
            // Opaque secondary (glass.muted is #…99; ClearType ignores ink alpha).
            props.message === '' ? null : h('text', { style: { fontSize: 13, color: '#6E6E73', textAlign: 'center', width: '100%' } }, props.message),
            h('view', { style: { flexDirection: 'row', gap: 8, width: '100%' } }, [
              props.cancelText === '' ? null : button(props.cancelText, '#78788033', glass.label, () => {
                emit('cancel')
                close()
              }),
              button(props.confirmText, glass.blue, '#FFFFFF', () => {
                emit('confirm')
                close()
              }),
            ]),
          ]),
        ]),
      ])
    }
  },
})
