import { existsSync } from 'node:fs'
import { appendFile, rm } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { expect, it } from 'vitest'
import { buildGoHost } from '../src/go-host'
import { createNewApplication } from '../src/scaffold'

const repositoryRoot = fileURLToPath(new URL('../../../', import.meta.url))

it('builds a generated application Go module', async () => {
  const name = `go-host-test-${Date.now()}`
  const result = await createNewApplication(path.join(repositoryRoot, 'apps'), name, '0.0.0')
  try {
    await appendFile(
      path.join(result.directory, 'go.mod'),
      `\nreplace github.com/r1cardohj/vuedraw => ${repositoryRoot.replace(/\\/g, '/')}\n`,
    )
    const executable = path.join(result.directory, 'node_modules', '.vuedraw', 'go-host-test.exe')
    await buildGoHost(result.directory, executable, true)
    expect(existsSync(executable)).toBe(true)
  } finally {
    await rm(result.directory, { recursive: true, force: true })
  }
}, 120_000)

it('rejects go mode without a root go.mod', async () => {
  const name = `go-host-missing-${Date.now()}`
  const result = await createNewApplication(path.join(repositoryRoot, 'apps'), name, '0.0.0')
  try {
    await rm(path.join(result.directory, 'go.mod'))
    await expect(buildGoHost(result.directory, path.join(result.directory, 'out.exe'), false))
      .rejects.toThrow('requires a go.mod')
  } finally {
    await rm(result.directory, { recursive: true, force: true })
  }
})
