import { readFile } from 'node:fs/promises'
import path from 'node:path'
import type { Plugin } from 'vite'

export interface WindowConfig {
  title?: string
  width?: number
  height?: number
  minWidth?: number
  minHeight?: number
  resizable?: boolean
}

export type NativeFeature = 'fs' | 'http' | 'markdown'

export interface ReleaseConfig {
  name?: string
  identifier?: string
  publisher?: string
  version?: string
  copyright?: string
  icon?: {
    darwin?: string
    windows?: string
  }
}

export interface MoejsConfig {
  /**
   * Build-time only: compile moejs with its JIT (`-tags moejs_jit`).
   * VueDraw never reads this at runtime, so changing it requires a rebuild
   * (and restarting `vuedraw dev`). `--jit` / `--no-jit` override it.
   */
  jit?: boolean
}

export interface ApplicationConfig {
  window?: WindowConfig
  native?: { features: NativeFeature[] }
  moejs?: MoejsConfig
  release?: ReleaseConfig
}

function invalidConfig(message: string): Error {
  return new Error(`Invalid vuedraw.config.json: ${message}`)
}

function object(value: unknown, name: string): Record<string, unknown> {
  if (typeof value !== 'object' || value === null || Array.isArray(value)) {
    throw invalidConfig(`${name} must be an object`)
  }
  return value as Record<string, unknown>
}

function parseWindowConfig(value: unknown): WindowConfig {
  const window = object(value, 'window')
  const result: WindowConfig = {}
  if (window.title !== undefined) {
    if (typeof window.title !== 'string') throw invalidConfig('window.title must be a string')
    result.title = window.title
  }
  for (const key of ['width', 'height', 'minWidth', 'minHeight'] as const) {
    const size = window[key]
    if (size === undefined) continue
    if (typeof size !== 'number' || !Number.isInteger(size) || size <= 0) {
      throw invalidConfig(`window.${key} must be a positive integer`)
    }
    result[key] = size
  }
  if (window.resizable !== undefined) {
    if (typeof window.resizable !== 'boolean') throw invalidConfig('window.resizable must be a boolean')
    result.resizable = window.resizable
  }
  return result
}

function parseNativeConfig(value: unknown): ApplicationConfig['native'] {
  const native = object(value, 'native')
  if (native.features === undefined) return { features: [] }
  if (!Array.isArray(native.features)) throw invalidConfig('native.features must be an array')
  const features: NativeFeature[] = []
  for (const feature of native.features) {
    if (feature !== 'fs' && feature !== 'http' && feature !== 'markdown') {
      throw invalidConfig('native.features entries must be "fs", "http" or "markdown"')
    }
    features.push(feature)
  }
  return { features }
}

function parseMoejsConfig(value: unknown): MoejsConfig {
  const moejs = object(value, 'moejs')
  const result: MoejsConfig = {}
  if (moejs.jit !== undefined) {
    if (typeof moejs.jit !== 'boolean') throw invalidConfig('moejs.jit must be a boolean')
    result.jit = moejs.jit
  }
  return result
}

function parseReleaseConfig(value: unknown): ReleaseConfig {
  const release = object(value, 'release')
  const result: ReleaseConfig = {}
  for (const key of ['name', 'identifier', 'publisher', 'version', 'copyright'] as const) {
    const setting = release[key]
    if (setting === undefined) continue
    if (typeof setting !== 'string' || !setting.trim()) throw invalidConfig(`release.${key} must be a non-empty string`)
    result[key] = setting
  }
  if (release.icon !== undefined) {
    const icon = object(release.icon, 'release.icon')
    result.icon = {}
    for (const key of ['darwin', 'windows'] as const) {
      const setting = icon[key]
      if (setting === undefined) continue
      if (typeof setting !== 'string' || !setting.trim()) throw invalidConfig(`release.icon.${key} must be a non-empty string`)
      result.icon[key] = setting
    }
  }
  return result
}

function parseApplicationConfig(source: string): ApplicationConfig | undefined {
  let config: unknown
  try {
    config = JSON.parse(source)
  } catch (error) {
    throw invalidConfig(error instanceof Error ? error.message : String(error))
  }
  const value = object(config, 'the root value')
  const result: ApplicationConfig = {}
  if (value.window !== undefined) result.window = parseWindowConfig(value.window)
  if (value.native !== undefined) result.native = parseNativeConfig(value.native)
  if (value.moejs !== undefined) result.moejs = parseMoejsConfig(value.moejs)
  if (value.release !== undefined) result.release = parseReleaseConfig(value.release)
  return result.window === undefined && result.native === undefined && result.moejs === undefined &&
    result.release === undefined
    ? undefined
    : result
}

export async function loadVuedrawConfig(filename: string): Promise<ApplicationConfig | undefined> {
  let source: string
  try {
    source = await readFile(filename, 'utf-8')
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'ENOENT') return undefined
    throw error
  }
  return parseApplicationConfig(source)
}

/**
 * Resolves whether to build with moejs JIT. The CLI flag wins over
 * `moejs.jit` in vuedraw.config.json, which wins over the interpreter default.
 * `flag` is `undefined` when neither `--jit` nor `--no-jit` was passed.
 */
export function resolveMoejsJit(flag: boolean | undefined, config: ApplicationConfig | undefined): boolean {
  return flag ?? config?.moejs?.jit ?? false
}

/** Human-readable JIT mode for CLI build/release logs. */
export function describeMoejsJit(enabled: boolean): string {
  return enabled ? 'on (-tags moejs_jit)' : 'off (interpreter)'
}

export function vuedrawWindowConfig(): Plugin {
  let root = process.cwd()
  let config: ApplicationConfig | undefined

  return {
    name: 'vuedraw-window-config',
    configResolved(resolved) {
      root = resolved.root
    },
    async buildStart() {
      const filename = path.resolve(root, 'vuedraw.config.json')
      this.addWatchFile(filename)
      config = await loadVuedrawConfig(filename)
    },
    generateBundle(_options, bundle) {
      if (!config) return
      const configuration = JSON.stringify(JSON.stringify({ ...config.window, native: config.native }))
      for (const output of Object.values(bundle)) {
        if (output.type !== 'chunk' || !output.isEntry) continue
        output.code = `globalThis.__vuedrawNative.configureWindow(${configuration});\n${output.code}`
      }
    },
  }
}
