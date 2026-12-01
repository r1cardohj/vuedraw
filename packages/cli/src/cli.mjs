#!/usr/bin/env node

import { spawn } from 'node:child_process'
import { existsSync } from 'node:fs'
import { copyFile, mkdir, readFile, rm, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { build as viteBuild } from 'vite'
import { vuedrawHmr } from './vite-plugin.ts'
import { acquireDevelopmentLock } from './development-lock.ts'
import { hostPackageName, resolvePrebuiltHost } from './host.ts'
import { createNewApplication, initApplication } from './scaffold.ts'
import { appendApplicationBundle } from './single.ts'
import { buildCustomHost } from './custom-host.ts'

const repositoryRoot = fileURLToPath(new URL(/* @vite-ignore */ '../../../', import.meta.url))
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

async function startDevelopment(appDirectory, appName, configFile, bundlePath, options) {
  const developmentDirectory = path.join(appDirectory, 'node_modules', '.vuedraw')
  await mkdir(developmentDirectory, { recursive: true })
  const lock = await acquireDevelopmentLock(path.join(developmentDirectory, 'dev.lock'), appName)
  process.once('exit', lock.release)

  let executablePath
  if (options.native) {
    const executableName = process.platform === 'win32' ? `${appName}-dev.exe` : `${appName}-dev`
    executablePath = path.join(developmentDirectory, executableName)
    await buildCustomHost(appDirectory, executablePath)
  } else if (options.hostPath) {
    executablePath = path.resolve(options.hostPath)
    if (!existsSync(executablePath)) throw new Error(`Host executable does not exist: ${executablePath}`)
  } else {
    executablePath = options.hostSource ? null : resolvePrebuiltHost()
    if (!executablePath) {
      if (!existsSync(path.join(desktopDirectory, 'go.mod'))) {
        const packageName = hostPackageName()
        throw new Error(packageName
          ? `Prebuilt host is missing. Install ${packageName} or use --host <path>.`
          : `No VueDraw host is available for ${process.platform}-${process.arch}.`)
      }
      const executableName = process.platform === 'win32' ? `${appName}-dev.exe` : `${appName}-dev`
      executablePath = path.join(developmentDirectory, executableName)
      await run('go', ['build', '-o', executablePath, '.'], desktopDirectory)
    }
  }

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
    application.once('error', (error) => {
      console.error(error.message)
      if (!closing) void shutdown()
    })
    application.once('exit', () => {
      if (!closing) void shutdown()
    })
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
  const args = process.argv.slice(3)
  if (command === 'new' || command === 'init') {
    if ((command === 'new' && args.length !== 1) || (command === 'init' && args.length > 1)) {
      throw new Error(command === 'new' ? 'Usage: vuedraw new <name>' : 'Usage: vuedraw init [dir]')
    }
    const cliPackage = JSON.parse(await readFile(fileURLToPath(new URL(/* @vite-ignore */ '../package.json', import.meta.url)), 'utf8'))
    const result = command === 'new'
      ? await createNewApplication(process.cwd(), args[0], cliPackage.version)
      : await initApplication(process.cwd(), args[0], cliPackage.version)
    console.log(`Created ${result.packageName} in ${result.directory}`)
    const relative = path.relative(process.cwd(), result.directory)
    if (relative) console.log(`\nNext steps:\n  cd ${relative}\n  npm install\n  npm run dev`)
    else console.log('\nNext steps:\n  npm install\n  npm run dev')
    return
  }
  if (command !== 'dev' && command !== 'build') {
    throw new Error('Usage: vuedraw <new|init|dev|build> [options]')
  }
  const hostFlag = args.indexOf('--host')
  const options = {
    hostSource: args.includes('--host-source'),
    hostPath: hostFlag >= 0 ? args[hostFlag + 1] : null,
    single: args.includes('--single'),
  }
  if (hostFlag >= 0 && !options.hostPath) throw new Error('--host requires a path')

  const appDirectory = process.cwd()
  const packageJson = JSON.parse(await readFile(path.join(appDirectory, 'package.json'), 'utf8'))
  const appName = packageJson.name.split('/').at(-1)
  if (!appName) throw new Error('The application package must have a name')

  const outputDirectory = path.join(appDirectory, 'dist', 'desktop')
  const bundlePath = path.join(outputDirectory, 'app.js')
  const configFile = path.join(appDirectory, 'vite.desktop.config.ts')
  const nativeConfigFile = path.join(appDirectory, 'vuedraw.config.json')
  const nativeConfig = existsSync(nativeConfigFile)
    ? JSON.parse(await readFile(nativeConfigFile, 'utf-8'))
    : {}
  options.native = nativeConfig.native === true
  if (command === 'dev') {
    await startDevelopment(appDirectory, appName, configFile, bundlePath, options)
    return
  }

  await viteBuild({ configFile })
  const executableName = process.platform === 'win32' ? `${appName}.exe` : appName
  const executablePath = path.join(outputDirectory, executableName)
  let prebuiltHost = options.hostSource
    ? null
    : options.hostPath
      ? path.resolve(options.hostPath)
      : resolvePrebuiltHost()
  if (options.native) {
    const executableName = process.platform === 'win32' ? `${appName}-native.exe` : `${appName}-native`
    prebuiltHost = path.join(appDirectory, 'node_modules', '.vuedraw', executableName)
    await buildCustomHost(appDirectory, prebuiltHost)
  }
  if (prebuiltHost) {
    if (!existsSync(prebuiltHost)) throw new Error(`Host executable does not exist: ${prebuiltHost}`)
    if (options.single) {
      await appendApplicationBundle(prebuiltHost, bundlePath, executablePath)
      await rm(bundlePath)
    } else {
      await copyFile(prebuiltHost, executablePath)
      console.log(`Application bundle: ${bundlePath}`)
    }
    console.log(`Desktop application: ${executablePath}`)
    return
  }
  if (!existsSync(path.join(desktopDirectory, 'go.mod'))) {
    const packageName = hostPackageName()
    throw new Error(packageName
      ? `Prebuilt host is missing. Install ${packageName} or use --host <path>.`
      : `No VueDraw host is available for ${process.platform}-${process.arch}.`)
  }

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
