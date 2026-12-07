import { afterEach, describe, expect, it } from 'vitest'
import { closeWindow, focusWindow, onWindowClose, openWindow, quitApp, showWindow } from '../src/window'

const original = globalThis.__vuedrawNative
const originalClose = (globalThis as { __vuedrawWindowClose?: (id: string) => void }).__vuedrawWindowClose

afterEach(() => {
  globalThis.__vuedrawNative = original
  ;(globalThis as { __vuedrawWindowClose?: (id: string) => void }).__vuedrawWindowClose = originalClose
})

describe('window helpers', () => {
  it('invokes window.open / show / focus / close and app.quit', async () => {
    const calls: Array<{ method: string; payload: unknown }> = []
    globalThis.__vuedrawNative = {
      async invoke(method: string, payload: string) {
        calls.push({ method, payload: JSON.parse(payload) })
        if (method === 'window.open') {
          return JSON.stringify({ id: 'window-2' })
        }
        return '{}'
      },
    } as unknown as typeof globalThis.__vuedrawNative

    await expect(openWindow({ title: 'Preview', width: 640, height: 480 })).resolves.toEqual({ id: 'window-2' })
    await showWindow()
    await showWindow('window-2')
    await focusWindow('primary')
    await closeWindow('window-2')
    await closeWindow()
    await quitApp()

    expect(calls).toEqual([
      { method: 'window.open', payload: { title: 'Preview', width: 640, height: 480 } },
      { method: 'window.show', payload: {} },
      { method: 'window.show', payload: { id: 'window-2' } },
      { method: 'window.focus', payload: { id: 'primary' } },
      { method: 'window.close', payload: { id: 'window-2' } },
      { method: 'window.close', payload: {} },
      { method: 'app.quit', payload: null },
    ])
  })

  it('delivers window close events to listeners', () => {
    const seen: string[] = []
    const stop = onWindowClose((id) => {
      seen.push(id)
    })
    const bridge = (globalThis as { __vuedrawWindowClose?: (id: string) => void }).__vuedrawWindowClose
    expect(typeof bridge).toBe('function')
    bridge?.('window-2')
    expect(seen).toEqual(['window-2'])
    stop()
    bridge?.('window-3')
    expect(seen).toEqual(['window-2'])
  })
})
