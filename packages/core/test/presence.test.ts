import { ref } from '@vue/reactivity'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useAnimatedStyle } from '../src/motion'
import { usePresence } from '../src/presence'

let queue: Map<number, (timestamp: number) => void>
let nextFrameID: number

function frame(timestamp: number): void {
  const callbacks = [...queue.values()]
  queue.clear()
  callbacks.forEach((callback) => callback(timestamp))
}

beforeEach(() => {
  queue = new Map()
  nextFrameID = 1
  vi.stubGlobal('requestAnimationFrame', (callback: (timestamp: number) => void) => {
    const id = nextFrameID++
    queue.set(id, callback)
    return id
  })
  vi.stubGlobal('cancelAnimationFrame', (id: number) => { queue.delete(id) })
})

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('usePresence', () => {
  it('starts shown when open and hidden when closed', () => {
    const open = ref(true)
    const shown = usePresence(open)
    expect(shown.present.value).toBe(true)
    expect(shown.stage.value).toBe('shown')
    open.value = false
    const hidden = usePresence(open)
    expect(hidden.present.value).toBe(false)
    expect(hidden.stage.value).toBe('hidden')
  })

  it('enters through the enter stage on the next frame', () => {
    const open = ref(false)
    const presence = usePresence(open)
    open.value = true
    expect(presence.present.value).toBe(true)
    expect(presence.stage.value).toBe('enter')
    frame(0)
    expect(presence.stage.value).toBe('shown')
  })

  it('stays mounted through leave until settle', () => {
    const open = ref(true)
    const presence = usePresence(open)
    open.value = false
    expect(presence.stage.value).toBe('leave')
    expect(presence.present.value).toBe(true)
    presence.settle()
    expect(presence.present.value).toBe(false)
    expect(presence.stage.value).toBe('hidden')
  })

  it('ignores settle while shown', () => {
    const open = ref(true)
    const presence = usePresence(open)
    presence.settle()
    expect(presence.present.value).toBe(true)
    expect(presence.stage.value).toBe('shown')
  })

  it('resumes shown when reopened mid-leave', () => {
    const open = ref(true)
    const presence = usePresence(open)
    open.value = false
    expect(presence.stage.value).toBe('leave')
    open.value = true
    expect(presence.stage.value).toBe('shown')
    expect(presence.present.value).toBe(true)
    presence.settle()
    expect(presence.present.value).toBe(true)
  })
})

describe('useAnimatedStyle', () => {
  it('appends a transition declaration and tracks the target', () => {
    const opacity = ref(1)
    const style = useAnimatedStyle(() => ({ opacity: opacity.value }), {
      duration: 300,
      ease: 'linear',
      properties: ['opacity'],
    })
    expect(style.value).toEqual({ opacity: 1, transition: 'opacity 300ms linear' })
    opacity.value = 0
    expect(style.value).toEqual({ opacity: 0, transition: 'opacity 300ms linear' })
  })

  it('defaults to all with ease-out and supports delay', () => {
    const style = useAnimatedStyle(() => ({}), { delay: 50 })
    expect(style.value.transition).toBe('all 200ms ease-out 50ms')
  })
})