import { existsSync } from 'node:fs'
import { mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { afterEach, expect, it } from 'vitest'
import { MissingCommandError, packageApplication, parseReleaseTargets, windowsInstallerScript } from '../src/release'

const directories: string[] = []

async function temporaryApplication(): Promise<{ directory: string; executable: string }> {
  const directory = await mkdtemp(path.join(tmpdir(), 'vuedraw-release-'))
  directories.push(directory)
  const executable = path.join(directory, 'dist', 'desktop', 'sample-app')
  await mkdir(path.dirname(executable), { recursive: true })
  await writeFile(executable, 'standalone executable', { mode: 0o755 })
  return { directory, executable }
}

afterEach(async () => {
  await Promise.all(directories.splice(0).map((directory) => rm(directory, { recursive: true, force: true })))
})

it('parses and deduplicates cross-platform release targets', () => {
  expect(parseReleaseTargets('windows/amd64,darwin/arm64,windows/x64')).toEqual([
    { platform: 'win32', architecture: 'x64', goos: 'windows', goarch: 'amd64', directory: 'windows-amd64' },
    { platform: 'darwin', architecture: 'arm64', goos: 'darwin', goarch: 'arm64', directory: 'darwin-arm64' },
  ])
  expect(parseReleaseTargets(undefined, 'win32', 'x64')[0]?.directory).toBe('windows-amd64')
  expect(() => parseReleaseTargets('linux/amd64')).toThrow('Invalid release target')
  expect(() => parseReleaseTargets('darwin/universal')).toThrow('Invalid release target')
})

it('generates a per-user Windows installer with shortcuts and an uninstaller', () => {
  const script = windowsInstallerScript({
    appName: 'sample-app',
    productName: 'Sample $ App',
    version: '1.2.3',
    identifier: 'dev.example.sample',
    publisher: 'Example "Team"',
    executablePath: 'C:\\work\\sample-app.exe',
    outputPath: 'C:\\work\\sample-setup.exe',
  })
  expect(script).toContain('!define PRODUCT_NAME "Sample $$ App"')
  expect(script).toContain('!define PUBLISHER "Example $\\"Team$\\""')
  expect(script).toContain('InstallDir "$LOCALAPPDATA\\Programs\\${PRODUCT_NAME}"')
  expect(script).toContain('File "/oname=${APP_NAME}.exe" "${APP_EXECUTABLE}"')
  expect(script).toContain('CreateShortcut "$DESKTOP\\${PRODUCT_NAME}.lnk"')
  expect(script).toContain('WriteUninstaller "$INSTDIR\\Uninstall.exe"')
  expect(script).toContain('DeleteRegKey HKCU')
})

it('packages a macOS app and creates a DMG with an Applications shortcut', { skip: process.platform === 'win32' }, async () => {
  const { directory, executable } = await temporaryApplication()
  await writeFile(path.join(directory, 'vuedraw.config.json'), JSON.stringify({
    window: { title: 'Sample & App' },
    release: { identifier: 'dev.example.sample' },
  }))
  const commands: string[][] = []
  const output = await packageApplication({
    appDirectory: directory,
    appName: 'sample-app',
    version: '1.2.3',
    executablePath: executable,
    platform: 'darwin',
    architecture: 'arm64',
    hostPlatform: 'darwin',
    async runCommand(command, args) {
      commands.push([command, ...args])
      await writeFile(args.at(-1)!, 'dmg')
    },
  })

  const appBundle = path.join(directory, 'dist', 'release', 'Sample & App.app')
  const plist = await readFile(path.join(appBundle, 'Contents', 'Info.plist'), 'utf8')
  expect(plist).toContain('<key>CFBundleDisplayName</key><string>Sample &amp; App</string>')
  expect(plist).toContain('<key>CFBundleIdentifier</key><string>dev.example.sample</string>')
  expect(plist).toContain('<key>CFBundleShortVersionString</key><string>1.2.3</string>')
  expect(await readFile(path.join(appBundle, 'Contents', 'MacOS', 'sample-app'), 'utf8')).toBe('standalone executable')
  expect(commands[0]?.[0]).toBe('hdiutil')
  expect(commands[0]).toContain('Sample & App')
  expect(output).toBe(path.join(directory, 'dist', 'release', 'sample-app-1.2.3-macos-arm64.dmg'))
  expect(existsSync(output!)).toBe(true)
  expect(existsSync(path.join(directory, 'node_modules', '.vuedraw', 'release-dmg'))).toBe(false)
})

it('invokes NSIS for Windows releases', async () => {
  const { directory, executable } = await temporaryApplication()
  const commands: string[][] = []
  const output = await packageApplication({
    appDirectory: directory,
    appName: 'sample-app',
    version: '1.2.3',
    executablePath: executable,
    platform: 'win32',
    architecture: 'x64',
    async runCommand(command, args) {
      commands.push([command, ...args])
    },
  })
  expect(commands[0]?.[0]).toBe('makensis')
  const script = await readFile(commands[0]![1]!, 'utf8')
  expect(script).toContain('!define OUTPUT_FILE')
  expect(output).toBe(path.join(directory, 'dist', 'release', 'sample-app-1.2.3-windows-x64-setup.exe'))
})

it('keeps a macOS app but skips its DMG off macOS', { skip: process.platform === 'win32' }, async () => {
  const { directory, executable } = await temporaryApplication()
  const output = await packageApplication({
    appDirectory: directory,
    appName: 'sample-app',
    version: '1.2.3',
    executablePath: executable,
    platform: 'darwin',
    hostPlatform: 'win32',
    async runCommand() {
      throw new Error('hdiutil must not run off macOS')
    },
  })
  expect(output).toBeNull()
  expect(existsSync(path.join(directory, 'dist', 'release', 'sample-app.app', 'Contents', 'MacOS', 'sample-app'))).toBe(true)
})

it('skips a Windows installer with a note when NSIS is unavailable', async () => {
  const { directory, executable } = await temporaryApplication()
  const output = await packageApplication({
    appDirectory: directory,
    appName: 'sample-app',
    version: '1.2.3',
    executablePath: executable,
    platform: 'win32',
    async runCommand() {
      throw new MissingCommandError('makensis was not found')
    },
  })
  expect(output).toBeNull()
})

it('rejects unsupported release platforms', async () => {
  const { directory, executable } = await temporaryApplication()
  await expect(packageApplication({
    appDirectory: directory,
    appName: 'sample-app',
    version: '1.2.3',
    executablePath: executable,
    platform: 'linux',
  })).rejects.toThrow('vuedraw release does not support linux yet')
})
