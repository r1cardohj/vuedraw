import { describe, expect, it, vi } from 'vitest'
import { dispatchPointer, dispatchWheel } from '../src/events'
import { createFrame } from '../src/layout'
import { element, TestHost, text } from './helpers'

describe('dispatchPointer', () => {
  it('invokes the deepest handler without continuing to its ancestors', () => {
    const parentClick = vi.fn()
    const buttonClick = vi.fn()
    const button = element('button', {
      style: { width: 100, height: 40 },
      onClick: buttonClick,
    }, [text('Increment')])
    const container = element('view', {
      style: { width: 200, height: 150 },
      onClick: parentClick,
    }, [button])
    const frame = createFrame(element('root', {}, [container]), new TestHost())
    const event = { type: 'click' as const, x: 20, y: 20 }

    dispatchPointer(frame, event)

    expect(buttonClick).toHaveBeenCalledOnce()
    expect(buttonClick).toHaveBeenCalledWith(event)
    expect(parentClick).not.toHaveBeenCalled()
  })

  it('bubbles through elements without handlers and ignores clicks outside the layout', () => {
    const parentClick = vi.fn()
    const child = element('view', { style: { width: 100, height: 40 } })
    const container = element('view', {
      style: { width: 200, height: 150 },
      onClick: parentClick,
    }, [child])
    const frame = createFrame(element('root', {}, [container]), new TestHost())

    dispatchPointer(frame, { type: 'click', x: 20, y: 20 })
    dispatchPointer(frame, { type: 'click', x: 20, y: 100 })
    dispatchPointer(frame, { type: 'click', x: 201, y: 100 })

    expect(parentClick).toHaveBeenCalledTimes(2)
  })

  it('dispatches pointer lifecycle events to their corresponding handlers', () => {
    const pointerDown = vi.fn()
    const pointerUp = vi.fn()
    const pointerMove = vi.fn()
    const button = element('button', {
      style: { width: 100, height: 40 },
      onPointerdown: pointerDown,
      onPointerup: pointerUp,
      onPointermove: pointerMove,
    })
    const frame = createFrame(element('root', {}, [button]), new TestHost())

    dispatchPointer(frame, { type: 'pointerdown', x: 10, y: 10 })
    dispatchPointer(frame, { type: 'pointerup', x: 10, y: 10 })
    dispatchPointer(frame, { type: 'pointermove', x: 10, y: 10 })

    expect(pointerDown).toHaveBeenCalledOnce()
    expect(pointerUp).toHaveBeenCalledOnce()
    expect(pointerMove).toHaveBeenCalledOnce()
  })

  it('invokes every function in a handler array', () => {
    const first = vi.fn()
    const second = vi.fn()
    const button = element('button', {
      style: { width: 100, height: 40 },
      onClick: [first, second],
    })
    const frame = createFrame(element('root', {}, [button]), new TestHost())

    dispatchPointer(frame, { type: 'click', x: 10, y: 10 })

    expect(first).toHaveBeenCalledOnce()
    expect(second).toHaveBeenCalledOnce()
  })
})

describe('scroll hit testing', () => {
  it('uses a wider pointer target than the visual scrollbar', () => {
    const pointerDown = vi.fn()
    const scroll = element('scrollview', {
      style: { width: 100, height: 50 },
      onPointerdown: pointerDown,
    }, Array.from({ length: 3 }, () => element('view', { style: { height: 30 } })))
    const frame = createFrame(element('root', {}, [scroll]), new TestHost())

    dispatchPointer(frame, { type: 'pointerdown', x: 85, y: 10 })

    expect(pointerDown).toHaveBeenCalledOnce()
    expect(pointerDown.mock.calls[0]?.[0].scrollbar).toMatchObject({ thumb: true })
  })

  it('ignores clipped content and targets the visible scrolled child', () => {
    const first = vi.fn()
    const second = vi.fn()
    const third = vi.fn()
    const scroll = element('scrollview', {
      style: { width: 100, height: 40 },
      scrollTop: 40,
    }, [
      element('button', { style: { height: 30 }, onClick: first }),
      element('button', { style: { height: 30 }, onClick: second }),
      element('button', { style: { height: 30 }, onClick: third }),
    ])
    const frame = createFrame(element('root', {}, [scroll]), new TestHost())

    dispatchPointer(frame, { type: 'click', x: 10, y: 10 })
    dispatchPointer(frame, { type: 'click', x: 10, y: 45 })

    expect(first).not.toHaveBeenCalled()
    expect(second).toHaveBeenCalledOnce()
    expect(third).not.toHaveBeenCalled()
  })
})

describe('dispatchWheel', () => {
  it('bubbles to a scrollable ancestor with its current scroll metrics', () => {
    const wheel = vi.fn()
    const children = Array.from({ length: 3 }, () => element('view', {
      style: { width: 100, height: 30, flexShrink: 0 },
    }))
    const scroll = element('scrollview', {
      style: { width: 100, height: 50 },
      scrollTop: 20,
      onWheel: wheel,
    }, children)
    const frame = createFrame(element('root', {}, [scroll]), new TestHost())

    dispatchWheel(frame, { type: 'wheel', x: 10, y: 10, deltaY: 120 })

    expect(wheel).toHaveBeenCalledWith({
      type: 'wheel',
      x: 10,
      y: 10,
      deltaY: 120,
      scrollTop: 20,
      maxScrollY: 40,
    })
  })
})
