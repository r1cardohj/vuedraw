import { describe, expect, it } from 'vitest'
import { createFrame } from '../src/layout'
import { registerStyles } from '../src/styles'
import { element, TestHost, text } from './helpers'

describe('createFrame', () => {
  it('measures text and generates drawing commands with padding', () => {
    const host = new TestHost()
    const label = element('text', {
      style: { color: '#2563eb', fontSize: 20, fontWeight: 600 },
    }, [text('Hi')])
    const container = element('view', {
      style: {
        width: '100%',
        height: '50%',
        padding: 10,
        backgroundColor: '#ffffff',
        borderRadius: 8,
      },
    }, [label])

    const frame = createFrame(element('root', {}, [container]), host)

    expect(frame.viewport).toEqual({ width: 320, height: 200 })
    expect(frame.boxes).toHaveLength(1)
    expect(frame.boxes[0]).toMatchObject({ x: 0, y: 0, width: 320, height: 100 })
    expect(frame.boxes[0]?.children[0]).toMatchObject({ x: 10, y: 10, width: 20, height: 24 })
    expect(frame.commands).toEqual([
      {
        kind: 'rect',
        x: 0,
        y: 0,
        width: 320,
        height: 100,
        color: '#ffffff',
        radius: 8,
      },
      {
        kind: 'text',
        text: 'Hi',
        x: 10,
        y: 30,
        color: '#2563eb',
        fontSize: 20,
        fontWeight: 600,
        clip: { x: 10, y: 10, width: 20, height: 24 },
      },
    ])
  })

  it('lays out row children using gap, justification, and cross-axis alignment', () => {
    const host = new TestHost()
    const first = element('view', { style: { width: 40, height: 20 } })
    const second = element('view', { style: { width: 60, height: 30 } })
    const container = element('view', {
      style: {
        width: '100%',
        height: 100,
        padding: 10,
        flexDirection: 'row',
        gap: 10,
        justifyContent: 'center',
        alignItems: 'center',
      },
    }, [first, second])

    const frame = createFrame(element('root', {}, [container]), host)
    const children = frame.boxes[0]?.children

    expect(children?.map(({ x, y, width, height }) => ({ x, y, width, height }))).toEqual([
      { x: 105, y: 40, width: 40, height: 20 },
      { x: 155, y: 35, width: 60, height: 30 },
    ])
  })

  it('distributes remaining main-axis space to growing children', () => {
    const host = new TestHost()
    const first = element('view', { style: { width: 40, height: 20 } })
    const growing = element('view', { style: { height: 20, flexGrow: 1 } })
    const last = element('view', { style: { width: 40, height: 20 } })
    const container = element('view', {
      style: { width: 300, height: 100, padding: 10, flexDirection: 'row', gap: 10 },
    }, [first, growing, last])

    const frame = createFrame(element('root', {}, [container]), host)
    const children = frame.boxes[0]?.children

    expect(children?.map(({ x, width }) => ({ x, width }))).toEqual([
      { x: 10, width: 40 },
      { x: 60, width: 180 },
      { x: 250, width: 40 },
    ])
  })

  it('caches repeated text measurements per render host', () => {
    const host = new TestHost()
    const root = element('root', {}, [element('text', {}, [text('Cached')])])
    createFrame(root, host)
    const initialCalls = host.measureTextCalls
    createFrame(root, host)
    expect(host.measureTextCalls).toBe(initialCalls)

    const otherHost = new TestHost()
    createFrame(root, otherHost)
    expect(otherHost.measureTextCalls).toBe(1)
  })

  it('resolves registered classes before inline styles', () => {
    const unregister = registerStyles('layout-test', {
      title: { color: '#111111', fontSize: 20 },
      large: { fontSize: 32 },
    })

    try {
      const label = element('text', {
        class: 'title large',
        style: { color: '#ff0000' },
      }, [text('Title')])
      const frame = createFrame(element('root', {}, [label]), new TestHost())

      expect(frame.boxes[0]?.style).toMatchObject({ color: '#ff0000', fontSize: 32 })
      expect(frame.commands[0]).toMatchObject({
        kind: 'text',
        color: '#ff0000',
        fontSize: 32,
      })
    } finally {
      unregister()
    }
  })
})

describe('caret', () => {
  it('reports the caret position of the focused input', () => {
    const input = element('input', { value: 'abcd', cursor: 2 })
    const frame = createFrame(element('root', {}, [input]), new TestHost(), input)

    expect(frame.caret).toEqual({ x: 28, y: 10, height: 19.2, fontSize: 16 })
  })

  it('has no caret without a focused input', () => {
    const input = element('input', { value: 'abcd' })
    const frame = createFrame(element('root', {}, [input]), new TestHost())

    expect(frame.caret).toBeNull()
  })
})

describe('flex shrink', () => {
  it('bounds a growing input inside a fixed-width row', () => {
    const input = element('input', {
      value: 'x'.repeat(200),
      style: { flexGrow: 1 },
    })
    const button = element('button', { style: { width: 60, flexShrink: 0 } }, [text('Add')])
    const row = element('view', { style: { width: 500, flexDirection: 'row', gap: 8 } }, [input, button])
    const frame = createFrame(element('root', {}, [row]), new TestHost())

    const rowBox = frame.boxes[0]
    const inputBox = rowBox?.children[0]
    const buttonBox = rowBox?.children[1]
    expect(inputBox?.width).toBeLessThanOrEqual(500 - 60 - 8)
    expect(buttonBox?.width).toBeGreaterThan(50)
    expect((inputBox?.x ?? 0) + (inputBox?.width ?? 0)).toBeLessThanOrEqual(buttonBox?.x ?? 0)
  })
})

describe('scroll containers', () => {
  it('preserves content height, clamps scrollTop, clips children, and draws a scrollbar', () => {
    const children = Array.from({ length: 3 }, (_, index) => element('view', {
      style: { width: 100, height: 30, backgroundColor: `color-${index}` },
    }))
    const scroll = element('scrollview', {
      style: { width: 100, height: 50 },
      scrollTop: 100,
    }, children)
    const frame = createFrame(element('root', {}, [scroll]), new TestHost())
    const box = frame.boxes[0]

    expect(box).toMatchObject({ scrollTop: 40, maxScrollY: 40 })
    expect(box?.children.map((child) => ({ y: child.y, height: child.height }))).toEqual([
      { y: -40, height: 30 },
      { y: -10, height: 30 },
      { y: 20, height: 30 },
    ])
    expect(frame.commands[0]?.clip).toEqual({ x: 0, y: 0, width: 100, height: 20 })
    expect(frame.commands.at(-1)).toMatchObject({
      kind: 'rect',
      x: 94,
      y: 50 - Math.max(20, 50 * 50 / 90),
      width: 6,
      color: '#94a3b8',
    })
  })

  it('combines clipping rectangles for nested scroll containers', () => {
    const content = element('view', {
      style: { width: 100, height: 80, backgroundColor: '#ffffff' },
    })
    const inner = element('scrollview', {
      style: { width: 100, height: 30 },
    }, [content])
    const outer = element('scrollview', {
      style: { width: 100, height: 20 },
    }, [inner])
    const frame = createFrame(element('root', {}, [outer]), new TestHost())

    expect(frame.commands[0]?.clip).toEqual({ x: 0, y: 0, width: 100, height: 20 })
  })
})

describe('input scrolling', () => {
  it('clips long value to the content box and keeps the caret visible', () => {
    const value = 'y'.repeat(100)
    const input = element('input', { value, cursor: value.length, style: { width: 100 } })
    const frame = createFrame(element('root', {}, [input]), new TestHost(), input)

    const textCommand = frame.commands.find((command) => command.kind === 'text')
    expect(textCommand?.clip).toEqual({ x: 12, y: 0, width: 76, height: 39.2 })
    expect(textCommand?.text.length).toBeLessThan(value.length)
    const caretCommand = frame.commands.find((command) => command.kind === 'rect' && command.width === 1)
    expect(caretCommand?.x).toBeGreaterThan(12)
    expect(caretCommand?.x).toBeLessThanOrEqual(88)
  })
})
