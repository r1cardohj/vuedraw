#!/usr/bin/env node

import { spawn } from 'node:child_process'
import { copyFile, mkdir, readFile, rm, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { build as viteBuild } from 'vite'
import { vuedrawHmr } from '../../../build/vite-plugin-vuedraw.ts'
import { acquireDevelopmentLock } from './development-lock.ts'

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

async function startDevelopment(appDirectory, appName, configFile, bundlePath) {
  const developmentDirectory = path.join(appDirectory, 'node_modules', '.vuedraw')
  await mkdir(developmentDirectory, { recursive: true })
  const lock = await acquireDevelopmentLock(path.join(developmentDirectory, 'dev.lock'), appName)
  process.once('exit', lock.release)
  const executableName = process.platform === 'win32' ? `${appName}-dev.exe` : `${appName}-dev`
  const executablePath = path.join(developmentDirectory, executableName)
  await run('go', ['build', '-o', executablePath, '.'], desktopDirectory)

  let application = null
  let closing = false

  const watcher = await viteBuild({
    configFile,
    mode: 'development',
    define: {
      'process.env.NODE_ENV': JSON.stringify('development'),
    },
    plugins: [vuedrawHmr()],
    build: { watch: {} },
  })
  watcher.on('event', (event) => {
    if (event.code === 'ERROR') {
      console.error(event.error)
      return
    }
    if (event.code !== 'BUNDLE_END') return
    void event.result?.close()
    if (application?.pid && application.exitCode === null && application.signalCode === null) return

    application = spawn(executablePath, ['-app', bundlePath, '-reload'], {
      cwd: path.dirname(bundlePath),
      stdio: 'inherit',
    })
    application.once('error', (error) => { console.error(error.message) })
  })

  async function shutdown() {
    if (closing) return
    closing = true
    await watcher.close()
    if (application) await stopProcess(application)
    lock.release()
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
