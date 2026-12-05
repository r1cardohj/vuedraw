import { cloneVNode, Comment, defineComponent, type VNode } from '@vue/runtime-core'
import { usePresence } from '@vuedraw/core'
import type { Style } from '@vuedraw/renderer-interface'

const poses: Record<string, { from: Style; to: Style }> = {
  fade: { from: { opacity: 0 }, to: { opacity: 1 } },
  'slide-up': {
    from: { opacity: 0, transform: 'translate(0px, 8px)' },
    to: { opacity: 1, transform: 'translate(0px, 0px)' },
  },
  scale: {
    from: { opacity: 0, transform: 'scale(0.95)' },
    to: { opacity: 1, transform: 'scale(1)' },
  },
}

export const transitionPoses = poses

function styleObject(value: unknown): Style {
  if (Array.isArray(value)) {
    return value.reduce<Style>((merged, item) => ({ ...merged, ...styleObject(item) }), {})
  }
  if (value && typeof value === 'object') return value as Style
  return {}
}

export { styleObject }

export const VTransition = defineComponent({
  name: 'VTransition',
  props: {
    show: { type: Boolean, required: true },
    name: { type: String, default: 'fade' },
    duration: { type: Number, default: 200 },
    ease: { type: String, default: 'ease-out' },
  },
  setup(props, { slots }) {
    const { present, stage, settle } = usePresence(() => props.show)
    return () => {
      if (!present.value) return null
      const child: VNode | undefined = (slots.default?.() ?? []).find((vnode) => vnode.type !== Comment)
      if (!child) return null
      const pose = poses[props.name] ?? poses.fade!
      const leavingOrEntering = stage.value === 'enter' || stage.value === 'leave'
      const style: Style = {
        ...styleObject(child.props?.style),
        ...(leavingOrEntering ? pose.from : pose.to),
        transition: `all ${props.duration}ms ${props.ease}`,
      }
      return cloneVNode(child, {
        style,
        onTransitionEnd: settle,
      })    }
  },
})