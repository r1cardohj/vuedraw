import { describe, expect, it, beforeEach, afterEach } from 'vitest'
import { CanvasOp, paintOp, presentCanvasCommand, replayPayload, resetCanvasLayers, viewOp } from './canvas-replay.js'

function mockCtx() {
  const calls = []
  const ctx = {
    calls,
    globalAlpha: 1,
    fillStyle: '#000',
    strokeStyle: '#000',
    lineWidth: 1,
    miterLimit: 10,
    lineCap: 'butt',
    lineJoin: 'miter',
    font: '',
    textBaseline: 'alphabetic',
    save() { calls.push(['save']) },
    restore() { calls.push(['restore']) },
    setTransform(...args) { calls.push(['setTransform', ...args]) },
    setLineDash(dash) { calls.push(['setLineDash', dash]) },
    beginPath() { calls.push(['beginPath']) },
    moveTo(...args) { calls.push(['moveTo', ...args]) },
    lineTo(...args) { calls.push(['lineTo', ...args]) },
    bezierCurveTo(...args) { calls.push(['bezierCurveTo', ...args]) },
    quadraticCurveTo(...args) { calls.push(['quadraticCurveTo', ...args]) },
    arc(...args) { calls.push(['arc', ...args]) },
    closePath() { calls.push(['closePath']) },
    fill(rule) { calls.push(['fill', rule]) },
    stroke() { calls.push(['stroke']) },
    clip() { calls.push(['clip']) },
    fillRect(...args) { calls.push(['fillRect', ...args]) },
    clearRect(...args) { calls.push(['clearRect', ...args]) },
    strokeRect(...args) { calls.push(['strokeRect', ...args]) },
    fillText(...args) { calls.push(['fillText', ...args]) },
    drawImage(...args) { calls.push(['drawImage', ...args]) },
    createLinearGradient() {
      return { addColorStop() {} }
    },
    createRadialGradient() {
      return { addColorStop() {} }
    },
  }
  return ctx
}

describe('viewOp', () => {
  it('decodes a round-cap stroke polyline like CheckBox', () => {
    // head + stroke attrs + path(M,L,L) + decor(no clip, no dash)
    const op = [
      CanvasOp.stroke, 0, 0, 0, 0, 0, 1, 1, 0, 0, 1, 0, 0,
      1.92, 10, 1, 1,
      3,
      0, 2, 3.52, 8.32,
      1, 2, 6.72, 11.52,
      1, 2, 12.48, 4.48,
      0, 0,
    ]
    const view = viewOp(['#ffffff'], op)
    expect(view.code).toBe(CanvasOp.stroke)
    expect(view.style.color).toBe('#ffffff')
    expect(view.lineWidth).toBeCloseTo(1.92)
    expect(view.lineCap).toBe('round')
    expect(view.lineJoin).toBe('round')
    expect(view.path.map((s) => s.t)).toEqual(['M', 'L', 'L'])
  })
})

describe('replayPayload', () => {
  it('strokes a path with round caps', () => {
    const ctx = mockCtx()
    const op = [
      CanvasOp.stroke, 0, 0, 0, 0, 0, 1, 1, 0, 0, 1, 0, 0,
      2, 10, 1, 1,
      2,
      0, 2, 1, 1,
      1, 2, 4, 4,
      0, 0,
    ]
    replayPayload(ctx, { s: ['#fff'], o: [op] })
    expect(ctx.lineCap).toBe('round')
    expect(ctx.calls.some((c) => c[0] === 'stroke')).toBe(true)
    expect(ctx.calls.some((c) => c[0] === 'moveTo' && c[1] === 1 && c[2] === 1)).toBe(true)
    expect(ctx.calls.some((c) => c[0] === 'lineTo' && c[1] === 4 && c[2] === 4)).toBe(true)
  })

  it('fills rects with the recorded transform', () => {
    const ctx = mockCtx()
    const op = [
      CanvasOp.fillRect, 1, 2, 3, 4, 0, 0.5, 2, 0, 0, 2, 10, 0,
      0, 0,
    ]
    replayPayload(ctx, { s: ['#ff0000'], o: [op] })
    expect(ctx.calls).toContainEqual(['setTransform', 2, 0, 0, 2, 10, 0])
    expect(ctx.calls).toContainEqual(['fillRect', 1, 2, 3, 4])
    expect(ctx.fillStyle).toBe('#ff0000')
    expect(ctx.globalAlpha).toBe(0.5)
  })

  it('multiplies op transforms by display scale like the desktop host', () => {
    const ctx = mockCtx()
    const op = [
      CanvasOp.stroke, 0, 0, 0, 0, 0, 1, 1, 0, 0, 1, 0, 0,
      1.92, 10, 1, 1,
      3,
      0, 2, 3.52, 8.32,
      1, 2, 6.72, 11.52,
      1, 2, 12.48, 4.48,
      0, 0,
    ]
    replayPayload(ctx, { s: ['#ffffff'], o: [op] }, () => null, 2)
    expect(ctx.calls).toContainEqual(['setTransform', 2, 0, 0, 2, 0, 0])
    expect(ctx.lineWidth).toBeCloseTo(1.92)
  })
})

describe('paintOp scale', () => {
  it('keeps logical coordinates while scaling the transform only', () => {
    const ctx = mockCtx()
    const view = viewOp(['#fff'], [
      CanvasOp.stroke, 0, 0, 0, 0, 0, 1, 1, 0, 0, 1, 0, 0,
      2, 10, 1, 1,
      2,
      0, 2, 1, 1,
      1, 2, 4, 4,
      0, 0,
    ])
    paintOp(ctx, view, () => null, 3)
    expect(ctx.calls).toContainEqual(['setTransform', 3, 0, 0, 3, 0, 0])
    expect(ctx.calls).toContainEqual(['moveTo', 1, 1])
    expect(ctx.calls).toContainEqual(['lineTo', 4, 4])
  })
})

describe('presentCanvasCommand', () => {
  beforeEach(() => {
    resetCanvasLayers()
  })

  afterEach(() => {
    resetCanvasLayers()
    // @ts-expect-error test cleanup
    delete globalThis.document
  })

  it('allocates an offscreen bitmap at ceil(logical * dpr) and replays at that scale', () => {
    /** @type {{ width: number, height: number, getContext: Function } | null} */
    let offscreen = null
    const layerCtx = mockCtx()
    globalThis.document = {
      createElement(tag) {
        if (tag !== 'canvas') throw new Error(`unexpected tag ${tag}`)
        offscreen = {
          width: 0,
          height: 0,
          getContext() { return layerCtx },
        }
        return offscreen
      },
    }
    const page = mockCtx()
    const stroke = [
      CanvasOp.stroke, 0, 0, 0, 0, 0, 1, 1, 0, 0, 1, 0, 0,
      1.92, 10, 1, 1,
      3,
      0, 2, 3.52, 8.32,
      1, 2, 6.72, 11.52,
      1, 2, 12.48, 4.48,
      0, 0,
    ]
    presentCanvasCommand(page, {
      owner: 7,
      x: 10,
      y: 20,
      width: 16,
      height: 16,
      canvas: { w: 16, h: 16, v: 1, s: ['#ffffff'], o: [stroke] },
    }, () => null, 2)

    expect(offscreen).not.toBeNull()
    expect(offscreen.width).toBe(32)
    expect(offscreen.height).toBe(32)
    expect(layerCtx.calls).toContainEqual(['setTransform', 2, 0, 0, 2, 0, 0])
    expect(page.calls.some((c) => c[0] === 'drawImage' && c[2] === 10 && c[3] === 20 && c[4] === 16 && c[5] === 16)).toBe(true)
  })
})
