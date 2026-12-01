#!/usr/bin/env node

import { spawn } from 'node:child_process'
import { existsSync } from 'node:fs'
import { copyFile, mkdir, readFile, rm } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { build as viteBuild } from 'vite'
import { vuedrawHmr } from './vite-plugin.ts'
import { acquireDevelopmentLock } from './development-lock.ts'
import { hostPackageName, resolvePrebuiltHost } from './host.ts'
import { createNewApplication, initApplication } from './scaffold.ts'
import { appendApplicationBundle } from './single.ts'
import { buildGoHost } from './go-host.ts'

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
  if (options.goHost) {
    const executableName = process.platform === 'win32' ? `${appName}-dev.exe` : `${appName}-dev`
    executablePath = path.join(developmentDirectory, executableName)
    await buildGoHost(appDirectory, executablePath, false)
  } else if (options.hostPath) {
    executablePath = path.resolve(options.hostPath)
    if (!existsSync(executablePath)) throw new Error(`Host executable does not exist: ${executablePath}`)
  } else {
    executablePath = resolvePrebuiltHost()
    if (!executablePath) {
      const packageName = hostPackageName()
      throw new Error(packageName
        ? `Prebuilt host is missing. Install ${packageName}, use --host <path>, or set "host": "go" in vuedraw.config.json.`
        : `No VueDraw host is available for ${process.platform}-${process.arch}. Use --host <path> or set "host": "go" in vuedraw.config.json.`)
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
  const hostMode = nativeConfig.host ?? (nativeConfig.native === true ? 'go' : 'prebuilt')
  if (hostMode !== 'go' && hostMode !== 'prebuilt') throw new Error(`Unknown host mode: ${hostMode}`)
  options.goHost = hostMode === 'go'
  if (options.goHost && !existsSync(path.join(appDirectory, 'go.mod'))) {
    throw new Error('Host mode "go" requires a go.mod in the application root. The native/ sub-module layout is no longer supported; use the scaffolded go.mod, main.go, and commands.go layout.')
  }
  if (command === 'dev') {
    await startDevelopment(appDirectory, appName, configFile, bundlePath, options)
    return
  }

  await viteBuild({ configFile })
  const executableName = process.platform === 'win32' ? `${appName}.exe` : appName
  const executablePath = path.join(outputDirectory, executableName)
  let prebuiltHost = options.hostPath
    ? path.resolve(options.hostPath)
    : resolvePrebuiltHost()
  if (options.goHost) {
    const hostName = process.platform === 'win32' ? `${appName}-host.exe` : `${appName}-host`
    prebuiltHost = path.join(appDirectory, 'node_modules', '.vuedraw', hostName)
    await mkdir(path.dirname(prebuiltHost), { recursive: true })
    await buildGoHost(appDirectory, prebuiltHost, true)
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
  const packageName = hostPackageName()
  throw new Error(packageName
    ? `Prebuilt host is missing. Install ${packageName}, use --host <path>, or set "host": "go" in vuedraw.config.json.`
    : `No VueDraw host is available for ${process.platform}-${process.arch}. Use --host <path> or set "host": "go" in vuedraw.config.json.`)
}

main().catch((error) => {
  console.error(error instanceof Error ? error.message : error)
  process.exitCode = 1
})
