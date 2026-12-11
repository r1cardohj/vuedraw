import { mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { build } from 'vite'
import { afterEach, expect, it } from 'vitest'
import { describeMoejsJit, loadVuedrawConfig, resolveMoejsJit, vuedrawWindowConfig } from '../src/window-config'

const directories: string[] = []

afterEach(async () => {
  await Promise.all(directories.splice(0).map((directory) => rm(directory, { recursive: true, force: true })))
})

async function buildBundle(config?: string): Promise<string> {
  const directory = await mkdtemp(path.join(tmpdir(), 'vuedraw-window-config-'))
  directories.push(directory)
  const entry = path.join(directory, 'main.ts')
  await writeFile(entry, 'globalThis.applicationStarted = true')
  if (config !== undefined) await writeFile(path.join(directory, 'vuedraw.config.json'), config)
  await build({
    configFile: false,
    root: directory,
    logLevel: 'silent',
    plugins: [vuedrawWindowConfig()],
    build: {
      minify: false,
      lib: { entry, name: 'ConfigTest', formats: ['iife'], fileName: () => 'app.js' },
    },
  })
  return readFile(path.join(directory, 'dist/app.js'), 'utf-8')
}

it('injects window configuration before application startup', async () => {
  const bundle = await buildBundle(JSON.stringify({
    window: { title: 'Todo', width: 960, height: 640, minWidth: 480, minHeight: 360, resizable: false },
  }))
  expect(bundle).toContain('globalThis.__vuedrawNative.configureWindow(')
  expect(bundle).toContain('Todo')
  expect(bundle.indexOf('configureWindow(')).toBeLessThan(bundle.indexOf('applicationStarted'))
})

it('injects enabled native features', async () => {
  const bundle = await buildBundle(JSON.stringify({ native: { features: ['fs', 'http', 'markdown'] } }))
  expect(bundle).toContain('configureWindow(')
  expect(bundle).toContain('native')
  expect(bundle).toContain('fs')
  expect(bundle).toContain('http')
  expect(bundle).toContain('markdown')
})

it('loads release metadata without injecting it into the application bundle', async () => {
  const directory = await mkdtemp(path.join(tmpdir(), 'vuedraw-release-config-'))
  directories.push(directory)
  const configPath = path.join(directory, 'vuedraw.config.json')
  await writeFile(configPath, JSON.stringify({
    release: {
      name: 'Sample App',
      identifier: 'dev.example.sample',
      publisher: 'Example',
      version: '1.2.3',
      copyright: 'Copyright Example',
      icon: { darwin: 'build/icon.icns', windows: 'build/icon.ico' },
    },
  }))
  expect(await loadVuedrawConfig(configPath)).toEqual({
    release: {
      name: 'Sample App',
      identifier: 'dev.example.sample',
      publisher: 'Example',
      version: '1.2.3',
      copyright: 'Copyright Example',
      icon: { darwin: 'build/icon.icns', windows: 'build/icon.ico' },
    },
  })
  expect(await buildBundle(JSON.stringify({ release: { name: 'Sample App' } }))).not.toContain('Sample App')
})

it('resolves moejs JIT from CLI flags and build-time configuration', () => {
  expect(resolveMoejsJit(undefined, undefined)).toBe(false)
  expect(resolveMoejsJit(undefined, { moejs: { jit: true } })).toBe(true)
  expect(resolveMoejsJit(false, { moejs: { jit: true } })).toBe(false)
  expect(resolveMoejsJit(true, { moejs: { jit: false } })).toBe(true)
})

it('describes the resolved moejs JIT mode for build logs', () => {
  expect(describeMoejsJit(true)).toBe('on (-tags moejs_jit)')
  expect(describeMoejsJit(false)).toBe('off (interpreter)')
})

it('loads the build-time moejs JIT setting without injecting it into the application bundle', async () => {
  const directory = await mkdtemp(path.join(tmpdir(), 'vuedraw-moejs-config-'))
  directories.push(directory)
  const configPath = path.join(directory, 'vuedraw.config.json')
  await writeFile(configPath, JSON.stringify({ moejs: { jit: true } }))
  expect(await loadVuedrawConfig(configPath)).toEqual({ moejs: { jit: true } })
  expect(await buildBundle(JSON.stringify({ moejs: { jit: true } }))).not.toContain('moejs')
})

it('rejects invalid moejs configuration', async () => {
  await expect(buildBundle('{"moejs":true}')).rejects.toThrow('moejs must be an object')
  await expect(buildBundle('{"moejs":{"jit":"yes"}}')).rejects.toThrow('moejs.jit must be a boolean')
})

it('leaves bundles unchanged when no configuration file exists', async () => {
  expect(await buildBundle()).not.toContain('configureWindow(')
})

it('rejects invalid window dimensions', async () => {
  await expect(buildBundle('{"window":{"width":0}}'))
    .rejects.toThrow('window.width must be a positive integer')
  await expect(buildBundle('{"window":{"height":1.5}}'))
    .rejects.toThrow('window.height must be a positive integer')
  await expect(buildBundle('{"window":{"minWidth":0}}'))
    .rejects.toThrow('window.minWidth must be a positive integer')
  await expect(buildBundle('{"window":{"resizable":"no"}}'))
    .rejects.toThrow('window.resizable must be a boolean')
})

it('rejects invalid release metadata', async () => {
  await expect(buildBundle('{"release":{"name":""}}'))
    .rejects.toThrow('release.name must be a non-empty string')
  await expect(buildBundle('{"release":{"identifier":42}}'))
    .rejects.toThrow('release.identifier must be a non-empty string')
  await expect(buildBundle('{"release":{"version":""}}'))
    .rejects.toThrow('release.version must be a non-empty string')
  await expect(buildBundle('{"release":{"icon":"icon.png"}}'))
    .rejects.toThrow('release.icon must be an object')
  await expect(buildBundle('{"release":{"icon":{"windows":42}}}'))
    .rejects.toThrow('release.icon.windows must be a non-empty string')
})

it('rejects invalid native feature configuration', async () => {
  await expect(buildBundle('{"native":true}')).rejects.toThrow('native must be an object')
  await expect(buildBundle('{"native":{"features":"fs"}}'))
    .rejects.toThrow('native.features must be an array')
  await expect(buildBundle('{"native":{"features":["network"]}}'))
    .rejects.toThrow('native.features entries must be "fs", "http" or "markdown"')
})
