import { existsSync } from 'node:fs'
import { mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { afterEach, expect, it, vi } from 'vitest'
import { MissingCommandError, packageApplication, parseReleaseTargets, resolveReleaseVersion, windowsInstallerScript } from '../src/release'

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
  vi.restoreAllMocks()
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

it('resolves the release version with the CLI override taking precedence', () => {
  expect(resolveReleaseVersion('0.0.0')).toBe('0.0.0')
  expect(resolveReleaseVersion('0.0.0', '1.2.3')).toBe('1.2.3')
  expect(resolveReleaseVersion('0.0.0', '1.2.3', '2.0.0-beta.1')).toBe('2.0.0-beta.1')
  expect(() => resolveReleaseVersion(undefined)).toThrow('release version must be a non-empty string')
  expect(() => resolveReleaseVersion('../1.2.3')).toThrow('cannot contain path separators')
})

it('generates a per-user Windows installer with shortcuts and an uninstaller', () => {
  const script = windowsInstallerScript({
    appName: 'sample-app',
    productName: 'Sample $ App',
    version: '1.2.3',
    identifier: 'dev.example.sample',
    publisher: 'Example "Team"',
    copyright: 'Copyright Example',
    iconPath: 'C:\\work\\sample.ico',
    executablePath: 'C:\\work\\sample-app.exe',
    outputPath: 'C:\\work\\sample-setup.exe',
  })
  expect(script).toContain('!define PRODUCT_NAME "Sample $$ App"')
  expect(script).toContain('!define PUBLISHER "Example $\\"Team$\\""')
  expect(script).toContain('!define MUI_ICON "${APP_ICON}"')
  expect(script).toContain('BrandingText "${PRODUCT_COPYRIGHT}"')
  expect(script).toContain('File "/oname=${APP_NAME}.ico" "${APP_ICON}"')
  expect(script).toContain('"$INSTDIR\\${APP_NAME}.exe" "" "$INSTDIR\\${APP_NAME}.ico"')
  expect(script).toContain('InstallDir "$LOCALAPPDATA\\Programs\\${PRODUCT_NAME}"')
  expect(script).toContain('File "/oname=${APP_NAME}.exe" "${APP_EXECUTABLE}"')
  expect(script).toContain('CreateShortcut "$DESKTOP\\${PRODUCT_NAME}.lnk"')
  expect(script).toContain('WriteUninstaller "$INSTDIR\\Uninstall.exe"')
  expect(script).toContain('DeleteRegKey HKCU')
})

it('packages a macOS app and creates a DMG with an Applications shortcut', { skip: process.platform === 'win32', timeout: 15_000 }, async () => {
  const { directory, executable } = await temporaryApplication()
  await writeFile(path.join(directory, 'vuedraw.config.json'), JSON.stringify({
    window: { title: 'Sample & App' },
    release: { identifier: 'dev.example.sample', copyright: 'Copyright & Example' },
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
  expect(plist).toContain('<key>CFBundleIconFile</key><string>vuedraw.icns</string>')
  expect(plist).toContain('<key>NSHumanReadableCopyright</key><string>Copyright &amp; Example</string>')
  expect(await readFile(path.join(appBundle, 'Contents', 'Resources', 'vuedraw.icns'))).toEqual(await readFile(new URL('../assets/vuedraw.icns', import.meta.url)))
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
  expect(script).toContain('!define MUI_ICON "${APP_ICON}"')
  expect(script).toContain('vuedraw.ico')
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
  const warning = vi.spyOn(console, 'warn').mockImplementation(() => {})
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
  expect(warning).toHaveBeenNthCalledWith(1, 'Skipping sample-app Windows installer: install NSIS and make makensis available on PATH')
  expect(warning).toHaveBeenNthCalledWith(2, 'To download NSIS automatically on Windows, run:\n  npm run release -- --install-nsis')
})

it('downloads NSIS on request and retries with the cached compiler', async () => {
  const { directory, executable } = await temporaryApplication()
  const makensis = path.join(directory, 'node_modules', '.vuedraw', 'tools', 'nsis-3.11', 'Bin', 'makensis.exe')
  const commands: string[][] = []
  const download = vi.fn(async () => makensis)
  const output = await packageApplication({
    appDirectory: directory,
    appName: 'sample-app',
    version: '1.2.3',
    executablePath: executable,
    platform: 'win32',
    hostPlatform: 'win32',
    installNsis: true,
    downloadNsis: download,
    async runCommand(command, args) {
      if (command === 'makensis') throw new MissingCommandError('makensis was not found')
      commands.push([command, ...args])
    },
  })
  expect(download).toHaveBeenCalledOnce()
  expect(download).toHaveBeenCalledWith(directory)
  expect(commands).toHaveLength(1)
  expect(commands[0]?.[0]).toBe(makensis)
  expect(output).toBe(path.join(directory, 'dist', 'release', 'sample-app-1.2.3-windows-x64-setup.exe'))
})

it('reuses a downloaded NSIS compiler without requiring the flag again', async () => {
  const { directory, executable } = await temporaryApplication()
  const makensis = path.join(directory, 'node_modules', '.vuedraw', 'tools', 'nsis-3.11', 'Bin', 'makensis.exe')
  await mkdir(path.dirname(makensis), { recursive: true })
  await writeFile(makensis, 'cached compiler')
  const commands: string[][] = []
  const download = vi.fn(async () => '')
  const output = await packageApplication({
    appDirectory: directory,
    appName: 'sample-app',
    version: '1.2.3',
    executablePath: executable,
    platform: 'win32',
    hostPlatform: 'win32',
    downloadNsis: download,
    async runCommand(command, args) {
      if (command === 'makensis') throw new MissingCommandError('makensis was not found')
      commands.push([command, ...args])
    },
  })
  expect(commands).toHaveLength(1)
  expect(commands[0]?.[0]).toBe(makensis)
  expect(download).not.toHaveBeenCalled()
  expect(output).toBe(path.join(directory, 'dist', 'release', 'sample-app-1.2.3-windows-x64-setup.exe'))
})

it('does not download the Windows NSIS distribution on another host', async () => {
  const { directory, executable } = await temporaryApplication()
  const download = vi.fn(async () => '')
  await expect(packageApplication({
    appDirectory: directory,
    appName: 'sample-app',
    version: '1.2.3',
    executablePath: executable,
    platform: 'win32',
    hostPlatform: 'darwin',
    installNsis: true,
    downloadNsis: download,
    async runCommand() {
      throw new MissingCommandError('makensis was not found')
    },
  })).rejects.toThrow('--install-nsis downloads NSIS only on Windows hosts')
  expect(download).not.toHaveBeenCalled()
})

it('uses custom icon paths and rejects invalid icon files', async () => {
  const { directory, executable } = await temporaryApplication()
  await mkdir(path.join(directory, 'build'))
  await writeFile(path.join(directory, 'build', 'product.ico'), 'icon')
  await writeFile(path.join(directory, 'vuedraw.config.json'), JSON.stringify({
    release: { icon: { windows: 'build/product.ico' } },
  }))
  await packageApplication({
    appDirectory: directory,
    appName: 'sample-app',
    version: '1.2.3',
    executablePath: executable,
    platform: 'win32',
    architecture: 'x64',
    async runCommand() {},
  })
  const script = await readFile(path.join(directory, 'node_modules', '.vuedraw', 'release.nsi'), 'utf8')
  expect(script).toContain(`!define APP_ICON "${path.join(directory, 'build', 'product.ico')}"`)

  await writeFile(path.join(directory, 'vuedraw.config.json'), JSON.stringify({
    release: { icon: { windows: 'build/product.png' } },
  }))
  await expect(packageApplication({
    appDirectory: directory,
    appName: 'sample-app',
    version: '1.2.3',
    executablePath: executable,
    platform: 'win32',
    architecture: 'x64',
    async runCommand() {},
  })).rejects.toThrow('release.icon.windows must reference an .ico file')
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
