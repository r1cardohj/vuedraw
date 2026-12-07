import { afterEach, describe, expect, it } from 'vitest'
import { quitApp, showWindow } from '../src/window'

const original = globalThis.__vuedrawNative

afterEach(() => {
  globalThis.__vuedrawNative = original
})

describe('window helpers', () => {
  it('invokes window.show and app.quit', async () => {
    const calls: string[] = []
    globalThis.__vuedrawNative = {
      async invoke(method: string) {
        calls.push(method)
        return '{}'
      },
    } as unknown as typeof globalThis.__vuedrawNative

    await showWindow()
    await quitApp()
    expect(calls).toEqual(['window.show', 'app.quit'])
  })
})
