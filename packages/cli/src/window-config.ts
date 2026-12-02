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

function invalidConfig(message: string): Error {
  return new Error(`Invalid vuedraw.config.json: ${message}`)
}

function parseWindowConfig(source: string): WindowConfig | undefined {
  let config: unknown
  try {
    config = JSON.parse(source)
  } catch (error) {
    throw invalidConfig(error instanceof Error ? error.message : String(error))
  }
  if (typeof config !== 'object' || config === null || Array.isArray(config)) {
    throw invalidConfig('the root value must be an object')
  }
  const window = (config as { window?: unknown }).window
  if (window === undefined) return undefined
  if (typeof window !== 'object' || window === null || Array.isArray(window)) {
    throw invalidConfig('window must be an object')
  }

  const value = window as Record<string, unknown>
  const result: WindowConfig = {}
  if (value.title !== undefined) {
    if (typeof value.title !== 'string') throw invalidConfig('window.title must be a string')
    result.title = value.title
  }
  for (const key of ['width', 'height', 'minWidth', 'minHeight'] as const) {
    const size = value[key]
    if (size === undefined) continue
    if (typeof size !== 'number' || !Number.isInteger(size) || size <= 0) {
      throw invalidConfig(`window.${key} must be a positive integer`)
    }
    result[key] = size
  }
  if (value.resizable !== undefined) {
    if (typeof value.resizable !== 'boolean') throw invalidConfig('window.resizable must be a boolean')
    result.resizable = value.resizable
  }
  return result
}

async function loadWindowConfig(filename: string): Promise<WindowConfig | undefined> {
  let source: string
  try {
    source = await readFile(filename, 'utf-8')
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'ENOENT') return undefined
    throw error
  }
  return parseWindowConfig(source)
}

export function vuedrawWindowConfig(): Plugin {
  let root = process.cwd()
  let config: WindowConfig | undefined

  return {
    name: 'vuedraw-window-config',
    configResolved(resolved) {
      root = resolved.root
    },
    async buildStart() {
      const filename = path.resolve(root, 'vuedraw.config.json')
      this.addWatchFile(filename)
      config = await loadWindowConfig(filename)
    },
    generateBundle(_options, bundle) {
      if (!config) return
      const configuration = JSON.stringify(JSON.stringify(config))
      for (const output of Object.values(bundle)) {
        if (output.type !== 'chunk' || !output.isEntry) continue
        output.code = `globalThis.__vuedrawNative.configureWindow(${configuration});\n${output.code}`
      }
    },
  }
}
