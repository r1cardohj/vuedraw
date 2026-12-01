import { existsSync } from 'node:fs'
import { mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { afterEach, describe, expect, it } from 'vitest'
import { acquireDevelopmentLock } from '../src/development-lock'

const directories: string[] = []

async function lockPath(): Promise<string> {
  const directory = await mkdtemp(path.join(tmpdir(), 'vuedraw-lock-'))
  directories.push(directory)
  return path.join(directory, 'dev.lock')
}

afterEach(async () => {
  await Promise.all(directories.splice(0).map((directory) => rm(directory, { recursive: true, force: true })))
})

describe('development lock', () => {
  it('rejects a second live instance and permits restart after release', async () => {
    const file = await lockPath()
    const first = await acquireDevelopmentLock(file, '@vuedraw/counter')

    await expect(acquireDevelopmentLock(file, '@vuedraw/counter')).rejects.toThrow(
      `Development is already running for @vuedraw/counter (PID ${process.pid})`,
    )
    expect(JSON.parse(await readFile(file, 'utf-8')).pid).toBe(process.pid)

    first.release()
    expect(existsSync(file)).toBe(false)
    const second = await acquireDevelopmentLock(file, '@vuedraw/counter')
    second.release()
  })

  it('replaces a stale lock', async () => {
    const file = await lockPath()
    await writeFile(file, JSON.stringify({ pid: 99999999, token: 'stale' }))

    const lock = await acquireDevelopmentLock(file, '@vuedraw/todo')

    expect(JSON.parse(await readFile(file, 'utf-8')).pid).toBe(process.pid)
    lock.release()
  })

  it('does not remove a replacement lock during release', async () => {
    const file = await lockPath()
    const lock = await acquireDevelopmentLock(file, '@vuedraw/counter')
    await writeFile(file, JSON.stringify({ pid: 99999999, token: 'replacement' }))

    lock.release()

    expect(JSON.parse(await readFile(file, 'utf-8')).token).toBe('replacement')
  })
})
