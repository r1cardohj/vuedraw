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
