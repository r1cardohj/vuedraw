#!/usr/bin/env node

import { spawn } from 'node:child_process'
import { copyFile, mkdir, readFile, rm, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { build as viteBuild } from 'vite'

const repositoryRoot = fileURLToPath(new URL('../../../', import.meta.url))
const desktopDirectory = path.join(repositoryRoot, 'desktop')

function run(command, args, cwd) {
  return new Promise((resolve, reject) => {
    const child = spawn(command, args, { cwd, stdio: 'inherit' })
    child.once('error', reject)
    child.once('exit', (code, signal) => {
      if (code === 0) resolve()
      else reject(new Error(`${command} exited with ${signal ?? `code ${code}`}`))
    })
  })
}

function stopProcess(child) {
  return new Promise((resolve) => {
    if (child.exitCode !== null || child.signalCode !== null) {
      resolve()
      return
    }
    child.once('error', resolve)
    child.once('exit', resolve)
    child.kill()
  })
}

function hmrBridgePlugin() {
  return {
    name: 'vuedraw-hmr-bridge',
    configResolved(config) {
      config.devServer = { config: { server: { hmr: true } } }
    },
    transform(code, id) {
      if (!id.endsWith('.vue')) return null
      const hmrId = JSON.stringify(id.replace(/\?.*$/, ''))
      const injected = `
_sfc_main.__hmrId = ${hmrId};
typeof __VUE_HMR_RUNTIME__ !== 'undefined' && __VUE_HMR_RUNTIME__.createRecord(_sfc_main.__hmrId, _sfc_main);
globalThis.__vuedrawNewComponents = globalThis.__vuedrawNewComponents || {};
globalThis.__vuedrawNewComponents[${hmrId}] = _sfc_main;
globalThis.__vuedrawHotAccept && globalThis.__vuedrawHotAccept(${hmrId}, (mod) => {
  if (!mod) return;
  const { default: updated, _rerender_only } = mod;
  if (_rerender_only) {
    __VUE_HMR_RUNTIME__.rerender(updated.__hmrId, updated.render);
  } else {
    __VUE_HMR_RUNTIME__.reload(updated.__hmrId, updated);
  }
});
`
      return { code: code + injected, map: null }
    },
    renderChunk(code) {
      return code
        .replace(/import\.meta\.hot\.accept/g, 'globalThis.__vuedrawHotAccept')
        .replace(/import\.meta\.hot\.on/g, 'globalThis.__vuedrawHotOn')
        .replace(/\bapp\.mount\(\)/g, 'globalThis.__vuedrawHMR ? null : app.mount()')
    },
  }
}

async function startDevelopment(appDirectory, appName, configFile, bundlePath) {
  const developmentDirectory = path.join(appDirectory, 'node_modules', '.vuedraw')
  await mkdir(developmentDirectory, { recursive: true })
  const executableName = process.platform === 'win32' ? `${appName}-dev.exe` : `${appName}-dev`
  const executablePath = path.join(developmentDirectory, executableName)
  await run('go', ['build', '-o', executablePath, '.'], desktopDirectory)

  let application = null
  let closing = false

  application = spawn(executablePath, ['-app', bundlePath, '-reload'], {
    cwd: path.dirname(bundlePath),
    stdio: 'inherit',
  })
  application.once('error', (error) => { console.error(error.message) })

  const watcher = await viteBuild({
    configFile,
    build: { watch: {} },
    plugins: [hmrBridgePlugin()],
  })
  watcher.on('event', (event) => {
    if (event.code === 'ERROR') console.error(event.error)
  })

  async function shutdown() {
    if (closing) return
    closing = true
    await watcher.close()
    if (application) await stopProcess(application)
    process.exit(0)
  }
  process.once('SIGINT', () => { void shutdown() })
  process.once('SIGTERM', () => { void shutdown() })
}

async function main() {
  const command = process.argv[2]
  if (command !== 'dev' && command !== 'build') {
    throw new Error('Usage: vuedraw <dev|build>')
  }

  const appDirectory = process.cwd()
  const packageJson = JSON.parse(await readFile(path.join(appDirectory, 'package.json'), 'utf8'))
  const appName = packageJson.name.split('/').at(-1)
  if (!appName) throw new Error('The application package must have a name')

  const outputDirectory = path.join(appDirectory, 'dist', 'desktop')
  const bundlePath = path.join(outputDirectory, 'app.js')
  const configFile = path.join(appDirectory, 'vite.desktop.config.ts')
  if (command === 'dev') {
    await startDevelopment(appDirectory, appName, configFile, bundlePath)
    return
  }

  await viteBuild({ configFile })
  const executableName = process.platform === 'win32' ? `${appName}.exe` : appName
  const executablePath = path.join(outputDirectory, executableName)
  const linkerFlags = process.platform === 'win32' ? '-s -w -H=windowsgui' : '-s -w'
  const generatedDirectory = path.join(desktopDirectory, 'generated')
  const embeddedSourcePath = path.join(desktopDirectory, 'bundle_embed.go')
  await mkdir(generatedDirectory, { recursive: true })
  try {
    await copyFile(bundlePath, path.join(generatedDirectory, 'app.js'))
    await writeFile(embeddedSourcePath, `//go:build vuedraw_embed

package main

import _ "embed"

//go:embed generated/app.js
var embeddedBundle string
`)
    await run('go', ['build', '-tags=vuedraw_embed', '-trimpath', `-ldflags=${linkerFlags}`, '-o', executablePath, '.'], desktopDirectory)
    await rm(bundlePath, { force: true })
  } finally {
    await rm(generatedDirectory, { recursive: true, force: true })
    await rm(embeddedSourcePath, { force: true })
  }
  console.log(`Desktop application: ${executablePath}`)
}

main().catch((error) => {
  console.error(error instanceof Error ? error.message : error)
  process.exitCode = 1
})
