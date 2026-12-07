import { afterEach, describe, expect, it } from 'vitest'
import { openDirectory, openFile, saveFile } from '../src/dialog'

const original = globalThis.__vuedrawNative

afterEach(() => {
  globalThis.__vuedrawNative = original
})

describe('dialog helpers', () => {
  it('invokes dialog.openFile with options', async () => {
    let method = ''
    let payload = ''
    globalThis.__vuedrawNative = {
      async invoke(nextMethod, nextPayload) {
        method = nextMethod
        payload = nextPayload
        return JSON.stringify({ canceled: false, paths: ['/tmp/a.md'] })
      },
    } as typeof globalThis.__vuedrawNative

    const result = await openFile({
      title: 'Open',
      filters: [{ name: 'Markdown', extensions: ['md'] }],
      multiple: true,
    })

    expect(method).toBe('dialog.openFile')
    expect(JSON.parse(payload)).toEqual({
      title: 'Open',
      filters: [{ name: 'Markdown', extensions: ['md'] }],
      multiple: true,
    })
    expect(result).toEqual({ canceled: false, paths: ['/tmp/a.md'] })
  })

  it('invokes dialog.saveFile and dialog.openDirectory', async () => {
    const calls: string[] = []
    globalThis.__vuedrawNative = {
      async invoke(method: string) {
        calls.push(method)
        return JSON.stringify({ canceled: true })
      },
    } as unknown as typeof globalThis.__vuedrawNative

    await expect(saveFile({ title: 'Save' })).resolves.toEqual({ canceled: true })
    await expect(openDirectory()).resolves.toEqual({ canceled: true })
    expect(calls).toEqual(['dialog.saveFile', 'dialog.openDirectory'])
  })
})
