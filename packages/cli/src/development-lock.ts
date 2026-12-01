import { randomUUID } from 'node:crypto'
import { readFileSync, rmSync } from 'node:fs'
import { open, readFile, rm } from 'node:fs/promises'

interface LockContents {
  pid: number
  token: string
}

export interface DevelopmentLock {
  release(): void
}

function processIsRunning(pid: number): boolean {
  if (!Number.isInteger(pid) || pid <= 0) return false
  try {
    process.kill(pid, 0)
    return true
  } catch (error) {
    return (error as NodeJS.ErrnoException).code === 'EPERM'
  }
}

async function readLock(lockPath: string): Promise<Partial<LockContents> | null> {
  try {
    return JSON.parse(await readFile(lockPath, 'utf-8')) as Partial<LockContents>
  } catch {
    return null
  }
}

export async function acquireDevelopmentLock(lockPath: string, appName: string): Promise<DevelopmentLock> {
  const token = randomUUID()

  for (;;) {
    let handle
    try {
      handle = await open(lockPath, 'wx')
    } catch (error) {
      if ((error as NodeJS.ErrnoException).code !== 'EEXIST') throw error
      const existing = await readLock(lockPath)
      if (existing?.pid && processIsRunning(existing.pid)) {
        throw new Error(`Development is already running for ${appName} (PID ${existing.pid})`)
      }
      await rm(lockPath, { force: true })
      continue
    }

    try {
      await handle.writeFile(JSON.stringify({ pid: process.pid, token } satisfies LockContents))
    } finally {
      await handle.close()
    }
    break
  }

  let released = false
  return {
    release() {
      if (released) return
      released = true
      try {
        const existing = JSON.parse(readFileSync(lockPath, 'utf-8')) as Partial<LockContents>
        if (existing.token === token) rmSync(lockPath)
      } catch {
      }
    },
  }
}
