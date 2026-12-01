import { mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import { hostPackageName, resolvePrebuiltHost } from '../src/host'

describe('prebuilt host resolution', () => {
  it('selects the package for the current platform', () => {
    expect(hostPackageName('win32', 'x64')).toBe('@vuedraw/host-win32-x64')
    expect(hostPackageName('darwin', 'arm64')).toBeNull()
  })

  it('resolves an installed executable', async () => {
    const directory = await mkdtemp(path.join(tmpdir(), 'vuedraw-host-'))
    try {
      const packageJson = path.join(directory, 'package.json')
      const executable = path.join(directory, 'bin', 'vuedraw-host.exe')
      await mkdir(path.dirname(executable), { recursive: true })
      await writeFile(packageJson, '{}')
      await writeFile(executable, 'host')

      const resolve = (id: string) => {
        expect(id).toBe('@vuedraw/host-win32-x64/package.json')
        return packageJson
      }
      expect(resolvePrebuiltHost('win32', 'x64', resolve)).toBe(executable)
    } finally {
      await rm(directory, { recursive: true, force: true })
    }
  })

  it('returns null when the package or executable is missing', () => {
    expect(resolvePrebuiltHost('win32', 'x64', () => { throw new Error('missing') })).toBeNull()
    expect(resolvePrebuiltHost('darwin', 'arm64')).toBeNull()
  })
})
