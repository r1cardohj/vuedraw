import { existsSync } from 'node:fs'
import { mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { build } from 'vite'
import { afterEach, describe, expect, it } from 'vitest'
import { createNewApplication, initApplication } from '../src/scaffold'

const repositoryRoot = fileURLToPath(new URL('../../../', import.meta.url))
const directories: string[] = []

async function temporaryDirectory(): Promise<string> {
  const directory = await mkdtemp(path.join(tmpdir(), 'vuedraw-scaffold-'))
  directories.push(directory)
  return directory
}

afterEach(async () => {
  await Promise.all(directories.splice(0).map((directory) => rm(directory, { recursive: true, force: true })))
})

describe('application scaffolding', () => {
  it('creates a standalone application layout', async () => {
    const cwd = await temporaryDirectory()
    const result = await createNewApplication(cwd, 'sample-app', '0.0.0')
    const files = [
      '.gitignore',
      'README.md',
      'package.json',
      'tsconfig.json',
      'vite.desktop.config.ts',
      'vuedraw.config.json',
      'go.mod',
      'main.go',
      'commands.go',
      'src/App.vue',
      'src/CounterValue.vue',
      'src/components.d.ts',
      'src/main.ts',
    ]
    for (const file of files) expect(existsSync(path.join(result.directory, file))).toBe(true)

    const packageJson = JSON.parse(await readFile(path.join(result.directory, 'package.json'), 'utf-8'))
    expect(packageJson.name).toBe('sample-app')
    expect(packageJson.scripts.release).toBe('vuedraw release')
    expect(packageJson.dependencies['@vuedraw/core']).toBe('0.0.0')
    const goMod = await readFile(path.join(result.directory, 'go.mod'), 'utf-8')
    expect(goMod).toContain('require github.com/r1cardohj/vuedraw v0.0.0')
    const config = await readFile(path.join(result.directory, 'vite.desktop.config.ts'), 'utf-8')
    expect(config).toContain("from '@vuedraw/cli/config'")
    expect(config).toContain('vuedrawWindowConfig()')
    expect(config).not.toContain('../../build')
    const windowConfig = JSON.parse(await readFile(path.join(result.directory, 'vuedraw.config.json'), 'utf-8'))
    expect(windowConfig.window).toEqual({
      title: 'sample-app', width: 800, height: 600, minWidth: 480, minHeight: 360, resizable: true,
    })
    expect(windowConfig.native).toEqual({ features: [] })
    expect(windowConfig.moejs).toEqual({ jit: false })
    expect(windowConfig.release).toEqual({ name: 'sample-app', identifier: 'dev.vuedraw.sample-app' })
  })

  it('rejects nonempty new targets without changing them', async () => {
    const cwd = await temporaryDirectory()
    const target = path.join(cwd, 'sample-app')
    await mkdir(target)
    await writeFile(path.join(target, 'keep.txt'), 'keep')

    await expect(createNewApplication(cwd, 'sample-app', '0.0.0')).rejects.toThrow('Target directory is not empty')
    expect(await readFile(path.join(target, 'keep.txt'), 'utf-8')).toBe('keep')
  })

  it('initializes around unrelated files but refuses component overwrites', async () => {
    const target = await temporaryDirectory()
    await writeFile(path.join(target, 'notes.txt'), 'keep')
    await initApplication(target, undefined, '0.0.0')
    expect(existsSync(path.join(target, 'src/main.ts'))).toBe(true)
    expect(await readFile(path.join(target, 'notes.txt'), 'utf-8')).toBe('keep')

    const conflicting = await temporaryDirectory()
    await mkdir(path.join(conflicting, 'src'))
    await writeFile(path.join(conflicting, 'src/App.vue'), 'original')
    await expect(initApplication(conflicting, undefined, '0.0.0')).rejects.toThrow('Refusing to overwrite')
    expect(await readFile(path.join(conflicting, 'src/App.vue'), 'utf-8')).toBe('original')
    expect(existsSync(path.join(conflicting, 'src/main.ts'))).toBe(false)
  })

  it('rejects invalid names', async () => {
    const cwd = await temporaryDirectory()
    await expect(createNewApplication(cwd, '---', '0.0.0')).rejects.toThrow('Invalid application name')
  })

  it('builds a generated application without repository-relative config', async () => {
    const name = `scaffold-test-${Date.now()}`
    const examples = path.join(repositoryRoot, 'examples')
    const result = await createNewApplication(examples, name, '0.0.0')
    directories.push(result.directory)
    try {
      await build({ configFile: path.join(result.directory, 'vite.desktop.config.ts'), logLevel: 'silent' })
      expect(existsSync(path.join(result.directory, 'dist/desktop/app.js'))).toBe(true)
    } finally {
      await rm(result.directory, { recursive: true, force: true })
    }
  }, 45_000)
})
