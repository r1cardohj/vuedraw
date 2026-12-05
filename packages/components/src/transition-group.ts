import { cloneVNode, Comment, Fragment, defineComponent, type VNode } from '@vue/runtime-core'
import { reactive } from '@vuedraw/core'
import type { LayoutEvent, Style } from '@vuedraw/renderer-interface'
import { styleObject, transitionPoses } from './transition'

type Key = string | number

interface Entry {
  stage: 'enter' | 'shown' | 'leave'
  delay: number
  height: number | null
  vnode: VNode
}

export const TransitionGroup = defineComponent({
  name: 'TransitionGroup',
  props: {
    stagger: { type: Number, default: 30 },
    duration: { type: Number, default: 200 },
    ease: { type: String, default: 'ease-out' },
    name: { type: String, default: 'fade' },
  },
  setup(props, { slots }) {
    const entries = reactive(new Map<Key, Entry>())
    let order: Key[] = []
    let flipScheduled = false
    let initial = true

    const scheduleFlip = () => {
      if (flipScheduled) return
      flipScheduled = true
      queueMicrotask(() => {
        flipScheduled = false
        for (const entry of entries.values()) {
          if (entry.stage === 'enter') entry.stage = 'shown'
        }
      })
    }

    return () => {
      const flatten = (vnodes: VNode[]): VNode[] =>
        vnodes.flatMap((vnode) => vnode.type === Fragment ? flatten(vnode.children as VNode[]) : [vnode])
      const desired = flatten(slots.default?.() ?? []).filter((vnode) => vnode.type !== Comment && vnode.key != null)
      const desiredKeys = desired.map((vnode) => vnode.key as Key)
      let addedEnter = false
      desired.forEach((vnode, index) => {
        const key = vnode.key as Key
        const existing = entries.get(key)
        if (!existing) {
          entries.set(key, { stage: initial ? 'shown' : 'enter', delay: index * props.stagger, height: null, vnode })
          if (!initial) addedEnter = true
        } else {
          existing.vnode = vnode
          if (existing.stage === 'leave') {
            existing.stage = 'shown'
            existing.delay = 0
          }
        }
      })
      for (const [key, entry] of entries) {
        if (!desiredKeys.includes(key)) entry.stage = 'leave'
      }
      const newOrder = desiredKeys.slice()
      for (const key of order.filter((k) => !desiredKeys.includes(k))) {
        newOrder.splice(Math.min(order.indexOf(key), newOrder.length), 0, key)
      }
      order = newOrder
      initial = false
      if (addedEnter) scheduleFlip()

      const pose = transitionPoses[props.name] ?? transitionPoses.fade!
      return newOrder.map((key) => {
        const entry = entries.get(key)!
        const active = entry.stage === 'enter' || entry.stage === 'leave'
        const style: Style = {
          ...styleObject(entry.vnode.props?.style),
          ...(active ? pose.from : pose.to),
          height: entry.stage === 'leave' ? 0 : (entry.height ?? undefined),
          overflowY: entry.stage === 'leave' ? 'hidden' : undefined,
          flexShrink: 0,
          transition: `all ${props.duration}ms ${props.ease} ${entry.stage === 'leave' ? 0 : entry.delay}ms`,
        }
        return cloneVNode(entry.vnode, {
          style,
          onLayout: (event: LayoutEvent) => { entry.height = event.height },
          onTransitionEnd: () => {
            if (entry.stage === 'leave') {
              entries.delete(key)
              order = order.filter((k) => k !== key)
            }
          },
        })
      })
    }
  },
})

// The SFC compiler resolves <TransitionGroup> to Vue's DOM built-in, so
// templates use this alias.
export const VTransitionGroup = TransitionGroup