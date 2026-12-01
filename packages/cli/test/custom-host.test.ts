import { existsSync } from 'node:fs'
import { writeFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { expect, it } from 'vitest'
import { buildCustomHost } from '../src/custom-host'
import { createNewApplication } from '../src/scaffold'
import { rm } from 'node:fs/promises'

const repositoryRoot = fileURLToPath(new URL('../../../', import.meta.url))

it('builds a generated application with native commands', async () => {
  const name = `native-test-${Date.now()}`
  const result = await createNewApplication(path.join(repositoryRoot, 'apps'), name, '0.0.0')
  try {
    await writeFile(path.join(result.directory, 'vuedraw.config.json'), '{"native":true}\n')
    const executable = path.join(result.directory, 'node_modules', '.vuedraw', 'native-test.exe')
    await buildCustomHost(result.directory, executable)
    expect(existsSync(executable)).toBe(true)
  } finally {
    await rm(result.directory, { recursive: true, force: true })
  }
}, 60_000)
