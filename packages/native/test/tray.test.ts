import { afterEach, describe, expect, it } from 'vitest'
import {
  createTray,
  destroyTray,
  onTrayClick,
  onTrayMenuClick,
  setTrayContextMenu,
  setTrayImage,
  setTrayTooltip,
} from '../src/tray'

const original = globalThis.__vuedrawNative
const originalClick = (globalThis as { __vuedrawTrayClick?: () => void }).__vuedrawTrayClick
const originalMenuClick = (globalThis as { __vuedrawTrayMenuClick?: (id: string) => void }).__vuedrawTrayMenuClick

afterEach(() => {
  globalThis.__vuedrawNative = original
  ;(globalThis as { __vuedrawTrayClick?: () => void }).__vuedrawTrayClick = originalClick
  ;(globalThis as { __vuedrawTrayMenuClick?: (id: string) => void }).__vuedrawTrayMenuClick = originalMenuClick
})

describe('tray helpers', () => {
  it('invokes tray.create / setTooltip / setImage / setContextMenu / destroy', async () => {
    const calls: Array<{ method: string; payload: unknown }> = []
    globalThis.__vuedrawNative = {
      async invoke(method: string, payload: string) {
        calls.push({ method, payload: JSON.parse(payload) })
        return '{}'
      },
    } as unknown as typeof globalThis.__vuedrawNative

    await createTray({ tooltip: 'VueDraw', image: '' })
    await setTrayTooltip('Markdown')
    await setTrayImage('/tmp/icon.ico')
    await setTrayContextMenu([
      { id: 'tray.show', label: 'Show' },
      { type: 'separator' },
      { id: 'tray.quit', label: 'Quit' },
    ])
    await destroyTray()

    expect(calls).toEqual([
      { method: 'tray.create', payload: { tooltip: 'VueDraw', image: '' } },
      { method: 'tray.setTooltip', payload: { tooltip: 'Markdown' } },
      { method: 'tray.setImage', payload: { image: '/tmp/icon.ico' } },
      {
        method: 'tray.setContextMenu',
        payload: {
          items: [
            { id: 'tray.show', label: 'Show' },
            { type: 'separator' },
            { id: 'tray.quit', label: 'Quit' },
          ],
        },
      },
      { method: 'tray.destroy', payload: null },
    ])
  })

  it('delivers tray clicks and menu clicks to listeners', () => {
    const clicks: string[] = []
    const stopClick = onTrayClick(() => {
      clicks.push('icon')
    })
    const stopMenu = onTrayMenuClick((id) => {
      clicks.push(id)
    })

    const clickBridge = (globalThis as { __vuedrawTrayClick?: () => void }).__vuedrawTrayClick
    const menuBridge = (globalThis as { __vuedrawTrayMenuClick?: (id: string) => void }).__vuedrawTrayMenuClick
    expect(typeof clickBridge).toBe('function')
    expect(typeof menuBridge).toBe('function')

    clickBridge?.()
    menuBridge?.('tray.show')
    expect(clicks).toEqual(['icon', 'tray.show'])

    stopClick()
    stopMenu()
    clickBridge?.()
    menuBridge?.('tray.quit')
    expect(clicks).toEqual(['icon', 'tray.show'])
  })
})
