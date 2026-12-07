import { spawn } from 'node:child_process'
import { existsSync } from 'node:fs'
import { rm, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { loadVuedrawConfig, type NativeFeature } from './window-config.ts'

export interface GoBuildTarget {
  goos: 'darwin' | 'windows'
  goarch: 'arm64' | 'amd64'
}

function runGo(cwd: string, args: string[], target?: GoBuildTarget): Promise<void> {
  return new Promise((resolve, reject) => {
    const child = spawn('go', args, {
      cwd,
      stdio: 'inherit',
      env: target ? { ...process.env, GOOS: target.goos, GOARCH: target.goarch, CGO_ENABLED: '0' } : process.env,
    })
    child.once('error', reject)
    child.once('exit', (code, signal) => {
      if (code === 0) resolve()
      else reject(new Error(`go exited with ${signal ?? `code ${code}`}`))
    })
  })
}

const embeddedBundleSource = `package main

import (
  _ "embed"

  "github.com/r1cardohj/vuedraw"
)

//go:embed dist/desktop/app.js
var embeddedApplicationBundle string

func init() {
  applicationBundle = vuedraw.BundleEmbedded(embeddedApplicationBundle)
}
`

export function nativeFeatureSource(features: NativeFeature[]): string {
  if (features.length === 0) return 'package main\n'
  const imports = ['  "github.com/r1cardohj/vuedraw/native"']
  const registrations: string[] = []
  if (features.includes('fs')) {
    imports.push('  nativefs "github.com/r1cardohj/vuedraw/native/fs"')
    registrations.push('  nativefs.Register(native.Default)')
  }
  if (features.includes('http')) {
    imports.push('  nativehttp "github.com/r1cardohj/vuedraw/native/http"')
    registrations.push('  nativehttp.Register(native.Default)')
  }
  if (features.includes('markdown')) {
    imports.push('  nativemarkdown "github.com/r1cardohj/vuedraw/native/markdown"')
    registrations.push('  nativemarkdown.Register(native.Default)')
  }
  return `package main\n\nimport (\n${imports.join('\n')}\n)\n\nfunc init() {\n${registrations.join('\n')}\n}\n`
}

export async function buildGoHost(
  appDirectory: string,
  executablePath: string,
  release: boolean,
  embedBundle = false,
  target?: GoBuildTarget,
): Promise<void> {
  if (!existsSync(path.join(appDirectory, 'go.mod'))) {
    throw new Error('Building requires a go.mod in the application root (see the scaffolded main.go and commands.go)')
  }
  const generatedFile = path.join(appDirectory, 'vuedraw_embed_gen.go')
  const nativeGeneratedFile = path.join(appDirectory, 'vuedraw_native_gen.go')
  const config = await loadVuedrawConfig(path.join(appDirectory, 'vuedraw.config.json'))
  if (embedBundle) {
    if (!existsSync(path.join(appDirectory, 'dist', 'desktop', 'app.js'))) {
      throw new Error('Embedding requires dist/desktop/app.js; run the Vite build first')
    }
    await writeFile(generatedFile, embeddedBundleSource, 'utf-8')
  }
  await writeFile(nativeGeneratedFile, nativeFeatureSource(config?.native?.features ?? []), 'utf-8')
  try {
    await runGo(appDirectory, ['mod', 'tidy'], target)
    const args = ['build']
    if (release) {
      const linkerFlags = process.platform === 'win32' ? '-s -w -H=windowsgui' : '-s -w'
      args.push('-trimpath', `-ldflags=${linkerFlags}`)
    }
    args.push('-o', executablePath, '.')
    await runGo(appDirectory, args, target)
  } finally {
    await rm(nativeGeneratedFile, { force: true })
    if (embedBundle) await rm(generatedFile, { force: true })
  }
}
