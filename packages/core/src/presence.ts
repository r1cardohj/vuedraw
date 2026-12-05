import { ref, watch, type Ref } from '@vue/reactivity'

export type PresenceStage = 'enter' | 'shown' | 'leave' | 'hidden'

export interface Presence {
  /** Whether the element should stay mounted; true until leave settles. */
  present: Ref<boolean>
  stage: Ref<PresenceStage>
  /** Call from the element's onTransitionEnd to finish a leave. */
  settle(): void
}

/**
 * Keeps an element mounted while it leaves: open=false moves to the
 * 'leave' stage instead of unmounting, and settle() (wired to the
 * element's onTransitionEnd) unmounts once the native transition ends.
 * The element must carry a `transition` style for the leave to animate
 * and report its end.
 */
export function usePresence(open: Ref<boolean> | (() => boolean)): Presence {
  const read = typeof open === 'function' ? open : () => open.value
  const present = ref(read())
  const stage = ref<PresenceStage>(read() ? 'shown' : 'hidden')

  watch(read, (isOpen) => {
    if (isOpen) {
      if (present.value) {
        stage.value = 'shown'
        return
      }
      present.value = true
      stage.value = 'enter'
      const advance = () => {
        if (stage.value === 'enter') stage.value = 'shown'
      }
      if (typeof globalThis.requestAnimationFrame === 'function') {
        globalThis.requestAnimationFrame(advance)
      } else {
        queueMicrotask(advance)
      }
    } else if (present.value) {
      stage.value = 'leave'
    }
  })

  const settle = () => {
    if (stage.value === 'leave') {
      present.value = false
      stage.value = 'hidden'
    } else if (stage.value === 'enter') {
      stage.value = 'shown'
    }
  }

  return { present, stage, settle }
}