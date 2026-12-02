import { spawn } from 'node:child_process'
import { existsSync } from 'node:fs'
import { rm, writeFile } from 'node:fs/promises'
import path from 'node:path'

function runGo(cwd: string, args: string[]): Promise<void> {
  return new Promise((resolve, reject) => {
    const child = spawn('go', args, { cwd, stdio: 'inherit' })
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

export async function buildGoHost(
  appDirectory: string,
  executablePath: string,
  release: boolean,
  embedBundle = false,
): Promise<void> {
  if (!existsSync(path.join(appDirectory, 'go.mod'))) {
    throw new Error('Building requires a go.mod in the application root (see the scaffolded main.go and commands.go)')
  }
  const generatedFile = path.join(appDirectory, 'vuedraw_embed_gen.go')
  if (embedBundle) {
    if (!existsSync(path.join(appDirectory, 'dist', 'desktop', 'app.js'))) {
      throw new Error('Embedding requires dist/desktop/app.js; run the Vite build first')
    }
    await writeFile(generatedFile, embeddedBundleSource, 'utf-8')
  }
  try {
    await runGo(appDirectory, ['mod', 'tidy'])
    const args = ['build']
    if (release) {
      const linkerFlags = process.platform === 'win32' ? '-s -w -H=windowsgui' : '-s -w'
      args.push('-trimpath', `-ldflags=${linkerFlags}`)
    }
    args.push('-o', executablePath, '.')
    await runGo(appDirectory, args)
  } finally {
    if (embedBundle) await rm(generatedFile, { force: true })
  }
}
