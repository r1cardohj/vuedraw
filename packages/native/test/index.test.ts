import { afterEach, describe, expect, it } from 'vitest'
import { getOperatingSystemInfo, invoke } from '../src/index'

const original = globalThis.__vuedrawNative

afterEach(() => {
  globalThis.__vuedrawNative = original
})

describe('native invoke', () => {
  it('serializes payloads and parses results', async () => {
    let receivedMethod = ''
    let receivedPayload = ''
    globalThis.__vuedrawNative = {
      async invoke(method, payload) {
        receivedMethod = method
        receivedPayload = payload
        return JSON.stringify({ platform: 'windows', architecture: 'x64' })
      },
    } as typeof globalThis.__vuedrawNative

    const result = await getOperatingSystemInfo()

    expect(receivedMethod).toBe('os.getInfo')
    expect(receivedPayload).toBe('null')
    expect(result).toEqual({ platform: 'windows', architecture: 'x64' })
  })

  it('passes structured payloads', async () => {
    globalThis.__vuedrawNative = {
      async invoke(_method, payload) {
        expect(JSON.parse(payload)).toEqual({ path: 'settings.json' })
        return '{}'
      },
    } as typeof globalThis.__vuedrawNative

    await invoke('fs.readFile', { path: 'settings.json' })
  })

  it('normalizes native errors', async () => {
    globalThis.__vuedrawNative = {
      async invoke() {
        throw 'unknown native method'
      },
    } as unknown as typeof globalThis.__vuedrawNative

    await expect(invoke('missing.method')).rejects.toThrow('unknown native method')
  })
})
