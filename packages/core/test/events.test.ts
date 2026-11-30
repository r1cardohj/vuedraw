import { describe, expect, it, vi } from 'vitest'
import { dispatchPointer } from '../src/events'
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
