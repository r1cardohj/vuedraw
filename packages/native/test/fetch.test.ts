import { afterEach, describe, expect, it } from 'vitest'
import { fetch } from '../src/fetch'

const original = globalThis.__vuedrawNative

afterEach(() => {
  globalThis.__vuedrawNative = original
})

describe('fetch', () => {
  it('passes request options and exposes response data', async () => {
    let payload: Record<string, unknown> = {}
    globalThis.__vuedrawNative = {
      async invoke(_method, value) {
        payload = JSON.parse(value)
        return JSON.stringify({
          url: 'https://example.com/api',
          status: 201,
          statusText: 'Created',
          headers: { 'X-Test': ['native'] },
          bodyText: '{"ok":true}',
          bodyBase64: 'AAEC/w==',
        })
      },
    } as typeof globalThis.__vuedrawNative

    const response = await fetch('https://example.com/api', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: '{}',
      timeoutMs: 1000,
    })

    expect(payload).toEqual({
      url: 'https://example.com/api',
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: '{}',
      timeoutMs: 1000,
    })
    expect(response.status).toBe(201)
    expect(response.statusText).toBe('Created')
    expect(response.ok).toBe(true)
    expect(response.headers['X-Test']).toEqual(['native'])
    await expect(response.json()).resolves.toEqual({ ok: true })
    await expect(response.text()).resolves.toBe('{"ok":true}')
    expect(Array.from(new Uint8Array(await response.arrayBuffer()))).toEqual([0, 1, 2, 255])
  })

  it('marks non-2xx responses as not ok', async () => {
    globalThis.__vuedrawNative = {
      async invoke() {
        return JSON.stringify({
          url: 'https://example.com/missing',
          status: 404,
          statusText: 'Not Found',
          headers: {},
          bodyText: 'missing',
          bodyBase64: '',
        })
      },
    } as unknown as typeof globalThis.__vuedrawNative

    const response = await fetch('https://example.com/missing')
    expect(response.ok).toBe(false)
    await expect(response.text()).resolves.toBe('missing')
  })
})
