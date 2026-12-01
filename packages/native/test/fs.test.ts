import { afterEach, describe, expect, it } from 'vitest'
import { exists, mkdir, readDirectory, readFile, remove, writeFile } from '../src/fs'

const original = globalThis.__vuedrawNative
const calls: Array<{ method: string; payload: unknown }> = []

afterEach(() => {
  globalThis.__vuedrawNative = original
  calls.splice(0)
})

function mockResult(result: unknown): void {
  globalThis.__vuedrawNative = {
    async invoke(method: string, payload: string) {
      calls.push({ method, payload: JSON.parse(payload) })
      return JSON.stringify(result)
    },
  } as typeof globalThis.__vuedrawNative
}

describe('file APIs', () => {
  it('uses appData and utf8 by default', async () => {
    mockResult({ data: 'contents' })
    await expect(readFile('settings.json')).resolves.toBe('contents')
    expect(calls[0]).toEqual({
      method: 'fs.readFile',
      payload: { path: 'settings.json', base: 'appData', encoding: 'utf8' },
    })
  })

  it('writes Base64 data', async () => {
    mockResult(null)
    await writeFile('image.bin', 'AAEC/w==', { base: 'absolute', encoding: 'base64' })
    expect(calls[0]).toEqual({
      method: 'fs.writeFile',
      payload: { path: 'image.bin', base: 'absolute', encoding: 'base64', data: 'AAEC/w==' },
    })
  })

  it('covers directory and lifecycle methods', async () => {
    mockResult([])
    await readDirectory('.')
    await mkdir('nested')
    await remove('nested')
    mockResult(true)
    await expect(exists('nested')).resolves.toBe(true)
    expect(calls.map((call) => call.method)).toEqual([
      'fs.readDirectory',
      'fs.mkdir',
      'fs.remove',
      'fs.exists',
    ])
  })
})
