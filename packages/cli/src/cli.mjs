#!/usr/bin/env node

import { spawn } from 'node:child_process'
import { existsSync } from 'node:fs'
import { copyFile, mkdir, readFile, rm } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { build as viteBuild } from 'vite'
import { vuedrawHmr } from './vite-plugin.ts'
import { acquireDevelopmentLock } from './development-lock.ts'
import { createNewApplication, initApplication } from './scaffold.ts'
import { appendApplicationBundle } from './single.ts'
import { buildGoHost } from './go-host.ts'
import { packageApplication, parseReleaseTargets, resolveReleaseVersion } from './release.ts'
import { describeMoejsJit, loadVuedrawConfig, resolveMoejsJit } from './window-config.ts'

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
  if (options.hostPath) {
    executablePath = path.resolve(options.hostPath)
    if (!existsSync(executablePath)) throw new Error(`Host executable does not exist: ${executablePath}`)
  } else {
    const executableName = process.platform === 'win32' ? `${appName}-dev.exe` : `${appName}-dev`
    executablePath = path.join(developmentDirectory, executableName)
    await buildGoHost(appDirectory, executablePath, false, false, undefined, options.moejsJit)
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
  if (command !== 'dev' && command !== 'build' && command !== 'release') {
    throw new Error('Usage: vuedraw <new|init|dev|build|release> [options]')
  }
  const hostFlag = args.indexOf('--host')
  const platformFlag = args.indexOf('--platform')
  const versionFlag = args.indexOf('--version')
  const installNsis = args.includes('--install-nsis')
  const split = args.includes('--split')
  const jit = args.includes('--jit')
  const noJit = args.includes('--no-jit')
  if (jit && noJit) throw new Error('--jit and --no-jit cannot be used together')
  const jitFlag = jit ? true : noJit ? false : undefined
  if (split && args.includes('--single')) throw new Error('--split and --single cannot be used together')
  if (command === 'release' && split) throw new Error('vuedraw release always embeds the application bundle; use vuedraw build --split for a split build')
  if (command === 'release' && hostFlag >= 0) throw new Error('vuedraw release builds each target from source and does not support --host')
  if (command !== 'release' && platformFlag >= 0) throw new Error('--platform is only available with vuedraw release')
  if (command !== 'release' && versionFlag >= 0) throw new Error('--version is only available with vuedraw release')
  if (command !== 'release' && installNsis) throw new Error('--install-nsis is only available with vuedraw release')
  if (platformFlag >= 0 && !args[platformFlag + 1]) throw new Error('--platform requires a comma-separated target list')
  if (versionFlag >= 0 && !args[versionFlag + 1]) throw new Error('--version requires a version')
  const options = {
    hostPath: hostFlag >= 0 ? args[hostFlag + 1] : null,
    split,
  }
  if (hostFlag >= 0 && !options.hostPath) throw new Error('--host requires a path')

  const appDirectory = process.cwd()
  const packageJson = JSON.parse(await readFile(path.join(appDirectory, 'package.json'), 'utf8'))
  const appName = packageJson.name.split('/').at(-1)
  if (!appName) throw new Error('The application package must have a name')
  const applicationConfig = await loadVuedrawConfig(path.join(appDirectory, 'vuedraw.config.json'))
  const moejsJit = resolveMoejsJit(jitFlag, applicationConfig)
  options.moejsJit = moejsJit
  const releaseTargets = command === 'release'
    ? parseReleaseTargets(platformFlag >= 0 ? args[platformFlag + 1] : undefined).map((target) => (
      moejsJit ? { ...target, directory: `${target.directory}-jit` } : target
    ))
    : []
  const releaseVersion = command === 'release'
    ? resolveReleaseVersion(packageJson.version, applicationConfig?.release?.version, versionFlag >= 0 ? args[versionFlag + 1] : undefined)
    : undefined

  const outputDirectory = path.join(appDirectory, 'dist', 'desktop')
  const bundlePath = path.join(outputDirectory, 'app.js')
  const configFile = path.join(appDirectory, 'vite.desktop.config.ts')
  if (command === 'build' || command === 'release') {
    console.log(options.hostPath
      ? 'moejs JIT: not applied (--host uses a prebuilt executable)'
      : `moejs JIT: ${describeMoejsJit(moejsJit)}`)
  }
  if (command === 'dev') {
    await startDevelopment(appDirectory, appName, configFile, bundlePath, options)
    return
  }

  await viteBuild({ configFile })
  if (command === 'release') {
    for (const target of releaseTargets) {
      const releaseDirectory = path.join(appDirectory, 'dist', 'release', target.directory)
      const executableName = target.platform === 'win32' ? `${appName}.exe` : appName
      const executablePath = path.join(releaseDirectory, executableName)
      const hostName = `${appName}-host-${target.directory}${target.platform === 'win32' ? '.exe' : ''}`
      const hostPath = path.join(appDirectory, 'node_modules', '.vuedraw', hostName)
      await mkdir(releaseDirectory, { recursive: true })
      await buildGoHost(appDirectory, hostPath, true, true, target, moejsJit)
      await copyFile(hostPath, executablePath)
      console.log(`Desktop application (${target.directory}${moejsJit ? ', moejs JIT' : ''}): ${executablePath}`)
      const installerPath = await packageApplication({
        appDirectory,
        appName,
        version: releaseVersion,
        executablePath,
        platform: target.platform,
        architecture: target.architecture,
        outputDirectory: releaseDirectory,
        installNsis,
      })
      if (installerPath) console.log(`Installer (${target.directory}): ${installerPath}`)
    }
    await rm(bundlePath)
    return
  }

  const executableName = process.platform === 'win32' ? `${appName}.exe` : appName
  const executablePath = path.join(outputDirectory, executableName)
  let hostPath = options.hostPath ? path.resolve(options.hostPath) : null
  if (!hostPath) {
    const hostName = process.platform === 'win32' ? `${appName}-host.exe` : `${appName}-host`
    hostPath = path.join(appDirectory, 'node_modules', '.vuedraw', hostName)
    await mkdir(path.dirname(hostPath), { recursive: true })
    await buildGoHost(appDirectory, hostPath, true, !options.split, undefined, options.moejsJit)
  }
  if (!existsSync(hostPath)) throw new Error(`Host executable does not exist: ${hostPath}`)
  if (options.split) {
    await copyFile(hostPath, executablePath)
    console.log(`Application bundle: ${bundlePath}`)
  } else {
    if (options.hostPath) await appendApplicationBundle(hostPath, bundlePath, executablePath)
    else await copyFile(hostPath, executablePath)
    await rm(bundlePath)
  }
  console.log(`Desktop application: ${executablePath}`)
}

main().catch((error) => {
  console.error(error instanceof Error ? error.message : error)
  process.exitCode = 1
})
