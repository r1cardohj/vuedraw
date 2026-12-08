import { readFile } from 'node:fs/promises'
import { expect, it } from 'vitest'
import { windowsIconResource } from '../src/windows-resource'

it('packs every ICO image into an amd64 COFF resource object', async () => {
  const icon = await readFile(new URL('../assets/vuedraw.ico', import.meta.url))
  const resource = windowsIconResource(icon, 'amd64')
  expect(resource.readUInt16LE(0)).toBe(0x8664)
  expect(resource.subarray(20, 25).toString()).toBe('.rsrc')
  expect(resource.readUInt16LE(52)).toBeGreaterThan(0)
  const count = icon.readUInt16LE(4)
  for (let index = 0; index < count; index++) {
    const entry = 6 + index * 16
    const length = icon.readUInt32LE(entry + 8)
    const offset = icon.readUInt32LE(entry + 12)
    expect(resource.includes(icon.subarray(offset, offset + length))).toBe(true)
  }
})

it('uses the arm64 COFF machine and relocation types', async () => {
  const icon = await readFile(new URL('../assets/vuedraw.ico', import.meta.url))
  const resource = windowsIconResource(icon, 'arm64')
  expect(resource.readUInt16LE(0)).toBe(0xaa64)
  const relocations = resource.readUInt16LE(52)
  const relocationsAt = resource.readUInt32LE(44)
  expect(resource.readUInt16LE(relocationsAt + 8)).toBe(0x0002)
  expect(resource.readUInt16LE(relocationsAt + (relocations - 1) * 10 + 8)).toBe(0x0002)
})

it('rejects malformed icon files', () => {
  expect(() => windowsIconResource(Buffer.from('not an icon'), 'amd64')).toThrow('valid ICO')
  const empty = Buffer.alloc(6)
  empty.writeUInt16LE(1, 2)
  expect(() => windowsIconResource(empty, 'amd64')).toThrow('contains no images')
})
