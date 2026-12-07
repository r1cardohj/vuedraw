import { afterEach, describe, expect, it } from 'vitest'
import { onMenuClick, setApplicationMenu } from '../src/menu'

const original = globalThis.__vuedrawNative
const originalClick = (globalThis as { __vuedrawMenuClick?: (id: string) => void }).__vuedrawMenuClick

afterEach(() => {
  globalThis.__vuedrawNative = original
  ;(globalThis as { __vuedrawMenuClick?: (id: string) => void }).__vuedrawMenuClick = originalClick
})

describe('menu helpers', () => {
  it('invokes menu.set with items payload', async () => {
    let method = ''
    let payload = ''
    globalThis.__vuedrawNative = {
      async invoke(nextMethod: string, nextPayload: string) {
        method = nextMethod
        payload = nextPayload
        return '{}'
      },
    } as unknown as typeof globalThis.__vuedrawNative

    await setApplicationMenu([
      {
        label: 'File',
        submenu: [{ id: 'file.open', label: 'Open', accelerator: 'CmdOrCtrl+O' }],
      },
    ])

    expect(method).toBe('menu.set')
    expect(JSON.parse(payload)).toEqual({
      items: [
        {
          label: 'File',
          submenu: [{ id: 'file.open', label: 'Open', accelerator: 'CmdOrCtrl+O' }],
        },
      ],
    })
  })

  it('delivers menu clicks to listeners', () => {
    const seen: string[] = []
    const stop = onMenuClick((id) => {
      seen.push(id)
    })
    const bridge = (globalThis as { __vuedrawMenuClick?: (id: string) => void }).__vuedrawMenuClick
    expect(typeof bridge).toBe('function')
    bridge?.('help.about')
    expect(seen).toEqual(['help.about'])
    stop()
    bridge?.('file.open')
    expect(seen).toEqual(['help.about'])
  })
})
