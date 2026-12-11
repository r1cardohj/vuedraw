import { existsSync } from 'node:fs'
import { appendFile, mkdir, readFile, rm, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { expect, it } from 'vitest'
import { buildGoHost, goBuildArgs, nativeFeatureSource } from '../src/go-host'
import { createNewApplication } from '../src/scaffold'

const repositoryRoot = fileURLToPath(new URL('../../../', import.meta.url))

it('passes -tags moejs_jit only when JIT is requested at build time', () => {
  expect(goBuildArgs('out', { release: true })).toEqual(['build', '-trimpath', '-ldflags=-s -w', '-o', 'out', '.'])
  expect(goBuildArgs('out', { release: true, moejsJit: true })).toEqual([
    'build',
    '-tags',
    'moejs_jit',
    '-trimpath',
    '-ldflags=-s -w',
    '-o',
    'out',
    '.',
  ])
})

it('generates only selected native feature imports', () => {
  expect(nativeFeatureSource([])).toBe('package main\n')
  const source = nativeFeatureSource(['fs', 'http', 'markdown'])
  expect(source).toContain('nativefs.Register(native.Default)')
  expect(source).toContain('nativehttp.Register(native.Default)')
  expect(source).toContain('nativemarkdown.Register(native.Default)')
  expect(nativeFeatureSource(['http'])).not.toContain('native/fs')
  expect(nativeFeatureSource(['http'])).not.toContain('native/markdown')
})

it('builds a generated application Go module', async () => {
  const name = `go-host-test-${Date.now()}`
  const result = await createNewApplication(path.join(repositoryRoot, 'examples'), name, '0.0.0')
  try {
    await appendFile(
      path.join(result.directory, 'go.mod'),
      `\nreplace github.com/r1cardohj/vuedraw => ${repositoryRoot.replace(/\\/g, '/')}\n`,
    )
    const executable = path.join(result.directory, 'node_modules', '.vuedraw', 'go-host-test.exe')
    await buildGoHost(result.directory, executable, true)
    expect(existsSync(executable)).toBe(true)
    expect(existsSync(path.join(result.directory, 'vuedraw_native_gen.go'))).toBe(false)
  } finally {
    await rm(result.directory, { recursive: true, force: true })
  }
}, 120_000)

it('cross-compiles a Windows host from another platform', async () => {
  const name = `go-host-windows-${Date.now()}`
  const result = await createNewApplication(path.join(repositoryRoot, 'examples'), name, '0.0.0')
  try {
    await appendFile(
      path.join(result.directory, 'go.mod'),
      `\nreplace github.com/r1cardohj/vuedraw => ${repositoryRoot.replace(/\\/g, '/')}\n`,
    )
    const executable = path.join(result.directory, 'node_modules', '.vuedraw', 'windows-host.exe')
    await buildGoHost(result.directory, executable, true, false, { goos: 'windows', goarch: 'amd64' })
    const executableBytes = await readFile(executable)
    expect(executableBytes.subarray(0, 2).toString()).toBe('MZ')
    const icon = await readFile(new URL('../assets/vuedraw.ico', import.meta.url))
    const imageLength = icon.readUInt32LE(14)
    const imageOffset = icon.readUInt32LE(18)
    expect(executableBytes.includes(icon.subarray(imageOffset, imageOffset + imageLength))).toBe(true)
    expect(existsSync(path.join(result.directory, 'vuedraw_windows_amd64.syso'))).toBe(false)
  } finally {
    await rm(result.directory, { recursive: true, force: true })
  }
}, 120_000)

it('embeds the application bundle for a standalone build', async () => {
  const name = `go-host-embed-${Date.now()}`
  const result = await createNewApplication(path.join(repositoryRoot, 'examples'), name, '0.0.0')
  try {
    await appendFile(
      path.join(result.directory, 'go.mod'),
      `\nreplace github.com/r1cardohj/vuedraw => ${repositoryRoot.replace(/\\/g, '/')}\n`,
    )
    const bundle = path.join(result.directory, 'dist', 'desktop', 'app.js')
    await mkdir(path.dirname(bundle), { recursive: true })
    const configPath = path.join(result.directory, 'vuedraw.config.json')
    const config = JSON.parse(await readFile(configPath, 'utf-8'))
    config.native = { features: ['fs', 'http'] }
    await writeFile(configPath, JSON.stringify(config), 'utf-8')
    const marker = 'vuedraw-go-embed-test-marker'
    await writeFile(bundle, `globalThis.embeddedBundleTest = "${marker}";`)
    const executable = path.join(result.directory, 'node_modules', '.vuedraw', 'go-host-embed-test.exe')
    await buildGoHost(result.directory, executable, true, true)
    expect(existsSync(executable)).toBe(true)
    expect((await readFile(executable)).includes(marker)).toBe(true)
    expect(existsSync(path.join(result.directory, 'vuedraw_embed_gen.go'))).toBe(false)
    expect(existsSync(path.join(result.directory, 'vuedraw_native_gen.go'))).toBe(false)
  } finally {
    await rm(result.directory, { recursive: true, force: true })
  }
}, 120_000)

it('requires an application bundle before embedding', async () => {
  const name = `go-host-embed-missing-${Date.now()}`
  const result = await createNewApplication(path.join(repositoryRoot, 'examples'), name, '0.0.0')
  try {
    await expect(buildGoHost(result.directory, path.join(result.directory, 'out.exe'), true, true))
      .rejects.toThrow('Embedding requires dist/desktop/app.js')
    expect(existsSync(path.join(result.directory, 'vuedraw_embed_gen.go'))).toBe(false)
  } finally {
    await rm(result.directory, { recursive: true, force: true })
  }
})

it('rejects go mode without a root go.mod', async () => {
  const name = `go-host-missing-${Date.now()}`
  const result = await createNewApplication(path.join(repositoryRoot, 'examples'), name, '0.0.0')
  try {
    await rm(path.join(result.directory, 'go.mod'))
    await expect(buildGoHost(result.directory, path.join(result.directory, 'out.exe'), false))
      .rejects.toThrow('requires a go.mod')
  } finally {
    await rm(result.directory, { recursive: true, force: true })
  }
})
