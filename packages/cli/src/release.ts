import { spawn } from 'node:child_process'
import { createHash } from 'node:crypto'
import { existsSync } from 'node:fs'
import { chmod, cp, mkdir, rename, rm, symlink, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { loadVuedrawConfig } from './window-config.ts'

export interface ReleaseOptions {
  appDirectory: string
  appName: string
  version: string
  executablePath: string
  platform?: NodeJS.Platform
  architecture?: string
  hostPlatform?: NodeJS.Platform
  outputDirectory?: string
  installNsis?: boolean
  runCommand?: (command: string, args: string[]) => Promise<void>
  downloadNsis?: (appDirectory: string) => Promise<string>
}

export function resolveReleaseVersion(packageVersion: unknown, configuredVersion?: string, override?: string): string {
  const version = override ?? configuredVersion ?? packageVersion
  if (typeof version !== 'string' || !version.trim()) throw new Error('The application release version must be a non-empty string')
  if (/[/\\]/.test(version)) throw new Error('The application release version cannot contain path separators')
  return version.trim()
}

export interface ReleaseTarget {
  platform: 'darwin' | 'win32'
  architecture: 'arm64' | 'x64'
  goos: 'darwin' | 'windows'
  goarch: 'arm64' | 'amd64'
  directory: string
}

export function parseReleaseTargets(value?: string, platform = process.platform, architecture = process.arch): ReleaseTarget[] {
  if (!value) {
    if (platform !== 'darwin' && platform !== 'win32') throw new Error(`vuedraw release does not support ${platform} yet`)
    return parseReleaseTargets(`${platform === 'darwin' ? 'darwin' : 'windows'}/${architecture === 'arm64' ? 'arm64' : 'amd64'}`, platform, architecture)
  }
  const targets: ReleaseTarget[] = []
  const seen = new Set<string>()
  for (const item of value.split(',')) {
    const [rawPlatform, rawArchitecture, extra] = item.trim().split('/')
    const targetPlatform = rawPlatform === 'darwin' || rawPlatform === 'macos' ? 'darwin' : rawPlatform === 'windows' ? 'win32' : undefined
    const targetArchitecture = rawArchitecture === 'arm64' || rawArchitecture === 'amd64' || rawArchitecture === 'x64' ? rawArchitecture : undefined
    if (!targetPlatform || !targetArchitecture || extra !== undefined) {
      throw new Error(`Invalid release target "${item}"; use darwin/arm64, darwin/amd64, windows/amd64 or windows/arm64`)
    }
    const goarch = targetArchitecture === 'x64' ? 'amd64' : targetArchitecture
    const outputArchitecture = goarch === 'amd64' ? 'x64' : 'arm64'
    const key = `${targetPlatform}/${goarch}`
    if (seen.has(key)) continue
    seen.add(key)
    targets.push({
      platform: targetPlatform,
      architecture: outputArchitecture,
      goos: targetPlatform === 'darwin' ? 'darwin' : 'windows',
      goarch,
      directory: `${targetPlatform === 'darwin' ? 'darwin' : 'windows'}-${goarch}`,
    })
  }
  if (targets.length === 0) throw new Error('--platform requires at least one release target')
  return targets
}

export class MissingCommandError extends Error {}

function run(command: string, args: string[]): Promise<void> {
  return new Promise((resolve, reject) => {
    const child = spawn(command, args, { stdio: 'inherit' })
    child.once('error', (error) => {
      if ((error as NodeJS.ErrnoException).code === 'ENOENT' && command === 'makensis') {
        reject(new MissingCommandError('makensis was not found on PATH'))
        return
      }
      reject(error)
    })
    child.once('exit', (code, signal) => {
      if (code === 0) resolve()
      else reject(new Error(`${command} exited with ${signal ?? `code ${code}`}`))
    })
  })
}

const nsisVersion = '3.11'
const nsisDownloadUrl = 'https://downloads.sourceforge.net/project/nsis/NSIS%203/3.11/nsis-3.11.zip'
const nsisSha256 = 'c7d27f780ddb6cffb4730138cd1591e841f4b7edb155856901cdf5f214394fa1'

function cachedNsisExecutable(appDirectory: string): string {
  return path.join(appDirectory, 'node_modules', '.vuedraw', 'tools', `nsis-${nsisVersion}`, 'Bin', 'makensis.exe')
}

export async function downloadNsis(appDirectory: string): Promise<string> {
  const toolsDirectory = path.join(appDirectory, 'node_modules', '.vuedraw', 'tools')
  const toolDirectory = path.join(toolsDirectory, `nsis-${nsisVersion}`)
  const executable = cachedNsisExecutable(appDirectory)
  if (existsSync(executable)) return executable

  const staging = path.join(toolsDirectory, `.nsis-${nsisVersion}-${process.pid}`)
  const archive = path.join(staging, 'nsis.zip')
  const extractor = path.join(staging, 'extract.ps1')
  const extracted = path.join(staging, 'extracted')
  await rm(staging, { recursive: true, force: true })
  await mkdir(extracted, { recursive: true })
  console.log(`Downloading NSIS ${nsisVersion}...`)
  try {
    const response = await fetch(nsisDownloadUrl, { signal: AbortSignal.timeout(120_000) })
    if (!response.ok) throw new Error(`NSIS download failed with HTTP ${response.status}`)
    const bytes = new Uint8Array(await response.arrayBuffer())
    const actualSha256 = createHash('sha256').update(bytes).digest('hex')
    if (actualSha256 !== nsisSha256) {
      throw new Error(`NSIS download checksum mismatch: expected ${nsisSha256}, received ${actualSha256}`)
    }
    await writeFile(archive, bytes)
    await writeFile(extractor, 'param([string]$archive, [string]$destination)\nExpand-Archive -LiteralPath $archive -DestinationPath $destination -Force\n')
    await run('powershell.exe', [
      '-NoProfile', '-NonInteractive', '-File', extractor,
      '-Archive', archive, '-Destination', extracted,
    ])
    const unpacked = path.join(extracted, `nsis-${nsisVersion}`)
    if (!existsSync(path.join(unpacked, 'Bin', 'makensis.exe'))) throw new Error('Downloaded NSIS archive does not contain Bin/makensis.exe')
    await rm(toolDirectory, { recursive: true, force: true })
    await rename(unpacked, toolDirectory)
    return executable
  } finally {
    await rm(staging, { recursive: true, force: true })
  }
}

function xml(value: string): string {
  return value.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;')
}

function nsis(value: string): string {
  return value.replace(/\$/g, () => '$$').replace(/"/g, '$\\"').replace(/[\r\n]/g, '')
}

function bundleIdentifier(appName: string, configured?: string): string {
  return configured || `dev.vuedraw.${appName.toLowerCase().replace(/[^a-z0-9.-]+/g, '-')}`
}

export function windowsInstallerScript(options: {
  appName: string
  productName: string
  version: string
  identifier: string
  publisher: string
  copyright?: string
  iconPath?: string
  executablePath: string
  outputPath: string
}): string {
  const values = {
    PRODUCT_NAME: options.productName,
    PRODUCT_VERSION: options.version,
    PRODUCT_ID: options.identifier,
    APP_NAME: options.appName,
    PUBLISHER: options.publisher,
    APP_EXECUTABLE: options.executablePath,
    OUTPUT_FILE: options.outputPath,
    ...(options.copyright ? { PRODUCT_COPYRIGHT: options.copyright } : {}),
    ...(options.iconPath ? { APP_ICON: options.iconPath } : {}),
  }
  const defines = Object.entries(values).map(([key, value]) => `!define ${key} "${nsis(value)}"`).join('\n')
  const icon = options.iconPath ? `!define MUI_ICON "\${APP_ICON}"
!define MUI_UNICON "\${APP_ICON}"
` : ''
  const installIcon = options.iconPath ? `  File "/oname=\${APP_NAME}.ico" "\${APP_ICON}"\n` : ''
  const shortcutIcon = options.iconPath ? ' "" "$INSTDIR\\\${APP_NAME}.ico"' : ''
  const displayIcon = options.iconPath ? '$INSTDIR\\\${APP_NAME}.ico' : '$INSTDIR\\\${APP_NAME}.exe'
  const uninstallIcon = options.iconPath ? `  Delete "$INSTDIR\\\${APP_NAME}.ico"\n` : ''
  const copyright = options.copyright ? `  BrandingText "\${PRODUCT_COPYRIGHT}"\n` : ''
  return `${defines}
${icon}Unicode true
Name "\${PRODUCT_NAME}"
OutFile "\${OUTPUT_FILE}"
InstallDir "$LOCALAPPDATA\\Programs\\\${PRODUCT_NAME}"
RequestExecutionLevel user
SetCompressor /SOLID lzma

!include "MUI2.nsh"
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

Section "Install"
${copyright}  SetOutPath "$INSTDIR"
  File "/oname=\${APP_NAME}.exe" "\${APP_EXECUTABLE}"
${installIcon}  WriteUninstaller "$INSTDIR\\Uninstall.exe"
  CreateDirectory "$SMPROGRAMS\\\${PRODUCT_NAME}"
  CreateShortcut "$SMPROGRAMS\\\${PRODUCT_NAME}\\\${PRODUCT_NAME}.lnk" "$INSTDIR\\\${APP_NAME}.exe"${shortcutIcon}
  CreateShortcut "$DESKTOP\\\${PRODUCT_NAME}.lnk" "$INSTDIR\\\${APP_NAME}.exe"${shortcutIcon}
  WriteRegStr HKCU "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\\${PRODUCT_ID}" "DisplayName" "\${PRODUCT_NAME}"
  WriteRegStr HKCU "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\\${PRODUCT_ID}" "DisplayVersion" "\${PRODUCT_VERSION}"
  WriteRegStr HKCU "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\\${PRODUCT_ID}" "Publisher" "\${PUBLISHER}"
  WriteRegStr HKCU "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\\${PRODUCT_ID}" "DisplayIcon" "${displayIcon}"
  WriteRegStr HKCU "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\\${PRODUCT_ID}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\\${PRODUCT_ID}" "UninstallString" "$INSTDIR\\Uninstall.exe"
  WriteRegDWORD HKCU "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\\${PRODUCT_ID}" "NoModify" 1
  WriteRegDWORD HKCU "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\\${PRODUCT_ID}" "NoRepair" 1
SectionEnd

Section "Uninstall"
  Delete "$INSTDIR\\\${APP_NAME}.exe"
${uninstallIcon}  Delete "$INSTDIR\\Uninstall.exe"
  Delete "$SMPROGRAMS\\\${PRODUCT_NAME}\\\${PRODUCT_NAME}.lnk"
  Delete "$DESKTOP\\\${PRODUCT_NAME}.lnk"
  RMDir "$SMPROGRAMS\\\${PRODUCT_NAME}"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\\${PRODUCT_ID}"
SectionEnd
`
}

interface PackagingOptions extends ReleaseOptions {
  platform: NodeJS.Platform
  architecture: string
  hostPlatform: NodeJS.Platform
  outputDirectory: string
  productName: string
  identifier: string
  publisher: string
  copyright?: string
  darwinIcon?: string
  windowsIcon?: string
  runCommand: (command: string, args: string[]) => Promise<void>
}

async function packageMac(options: PackagingOptions): Promise<string | null> {
  const appBundle = path.join(options.outputDirectory, `${options.productName}.app`)
  const contents = path.join(appBundle, 'Contents')
  const executableName = path.basename(options.executablePath)
  const iconName = options.darwinIcon ? path.basename(options.darwinIcon) : undefined
  const icon = iconName ? `  <key>CFBundleIconFile</key><string>${xml(iconName)}</string>\n` : ''
  const copyright = options.copyright ? `  <key>NSHumanReadableCopyright</key><string>${xml(options.copyright)}</string>\n` : ''
  await rm(appBundle, { recursive: true, force: true })
  await mkdir(path.join(contents, 'MacOS'), { recursive: true })
  await mkdir(path.join(contents, 'Resources'), { recursive: true })
  if (options.darwinIcon && iconName) await cp(options.darwinIcon, path.join(contents, 'Resources', iconName))
  await writeFile(path.join(contents, 'Info.plist'), `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDevelopmentRegion</key><string>en</string>
  <key>CFBundleDisplayName</key><string>${xml(options.productName)}</string>
  <key>CFBundleExecutable</key><string>${xml(executableName)}</string>
${icon}  <key>CFBundleIdentifier</key><string>${xml(options.identifier)}</string>
  <key>CFBundleInfoDictionaryVersion</key><string>6.0</string>
  <key>CFBundleName</key><string>${xml(options.productName)}</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>${xml(options.version)}</string>
  <key>CFBundleVersion</key><string>${xml(options.version)}</string>
  <key>LSMinimumSystemVersion</key><string>11.0</string>
  <key>NSHighResolutionCapable</key><true/>
${copyright}</dict>
</plist>
`)
  await cp(options.executablePath, path.join(contents, 'MacOS', executableName))
  await chmod(path.join(contents, 'MacOS', executableName), 0o755)
  if (options.hostPlatform !== 'darwin') {
    console.warn(`Skipping ${options.appName} DMG: disk images and macOS signing require a macOS host`)
    return null
  }

  const outputPath = path.join(options.outputDirectory, `${options.appName}-${options.version}-macos-${options.architecture}.dmg`)
  const staging = path.join(options.appDirectory, 'node_modules', '.vuedraw', 'release-dmg')
  await rm(staging, { recursive: true, force: true })
  await mkdir(staging, { recursive: true })
  try {
    await cp(appBundle, path.join(staging, `${options.productName}.app`), { recursive: true })
    await symlink('/Applications', path.join(staging, 'Applications'), 'dir')
    await rm(outputPath, { force: true })
    await options.runCommand('hdiutil', [
      'create', '-volname', options.productName, '-srcfolder', staging,
      '-ov', '-format', 'UDZO', '-imagekey', 'zlib-level=9', outputPath,
    ])
  } finally {
    await rm(staging, { recursive: true, force: true })
  }
  return outputPath
}

async function packageWindows(options: PackagingOptions): Promise<string> {
  const outputPath = path.join(options.outputDirectory, `${options.appName}-${options.version}-windows-${options.architecture}-setup.exe`)
  const scriptPath = path.join(options.appDirectory, 'node_modules', '.vuedraw', 'release.nsi')
  await mkdir(path.dirname(scriptPath), { recursive: true })
  await writeFile(scriptPath, windowsInstallerScript({
    appName: options.appName,
    productName: options.productName,
    version: options.version,
    identifier: options.identifier,
    publisher: options.publisher,
    copyright: options.copyright,
    iconPath: options.windowsIcon,
    executablePath: options.executablePath,
    outputPath,
  }))
  try {
    await options.runCommand('makensis', [scriptPath])
  } catch (error) {
    if (!(error instanceof MissingCommandError)) throw error
    const cached = options.hostPlatform === 'win32' ? cachedNsisExecutable(options.appDirectory) : ''
    if (cached && existsSync(cached)) {
      await options.runCommand(cached, [scriptPath])
      return outputPath
    }
    if (!options.installNsis) throw error
    if (options.hostPlatform !== 'win32') {
      throw new Error('--install-nsis downloads NSIS only on Windows hosts; install makensis manually for cross-platform packaging')
    }
    const makensis = await (options.downloadNsis ?? downloadNsis)(options.appDirectory)
    await options.runCommand(makensis, [scriptPath])
  }
  return outputPath
}

function applicationIcon(appDirectory: string, configured: string | undefined, platform: 'darwin' | 'windows'): string | undefined {
  if (!configured) return undefined
  const extension = platform === 'darwin' ? '.icns' : '.ico'
  if (path.extname(configured).toLowerCase() !== extension) {
    throw new Error(`release.icon.${platform} must reference an ${extension} file`)
  }
  const iconPath = path.resolve(appDirectory, configured)
  if (!existsSync(iconPath)) throw new Error(`Release icon does not exist: ${iconPath}`)
  return iconPath
}

export async function packageApplication(options: ReleaseOptions): Promise<string | null> {
  if (!existsSync(options.executablePath)) throw new Error(`Release executable does not exist: ${options.executablePath}`)
  const platform = options.platform ?? process.platform
  const architecture = options.architecture ?? process.arch
  const hostPlatform = options.hostPlatform ?? process.platform
  const runCommand = options.runCommand ?? run
  const config = await loadVuedrawConfig(path.join(options.appDirectory, 'vuedraw.config.json'))
  const productName = config?.release?.name || config?.window?.title || options.appName
  const identifier = bundleIdentifier(options.appName, config?.release?.identifier)
  const publisher = config?.release?.publisher || productName
  const copyright = config?.release?.copyright
  const defaultDarwinIcon = fileURLToPath(new URL(/* @vite-ignore */ '../assets/vuedraw.icns', import.meta.url))
  const defaultWindowsIcon = fileURLToPath(new URL(/* @vite-ignore */ '../assets/vuedraw.ico', import.meta.url))
  const darwinIcon = platform === 'darwin' ? applicationIcon(options.appDirectory, config?.release?.icon?.darwin ?? defaultDarwinIcon, 'darwin') : undefined
  const windowsIcon = platform === 'win32' ? applicationIcon(options.appDirectory, config?.release?.icon?.windows ?? defaultWindowsIcon, 'windows') : undefined
  const outputDirectory = options.outputDirectory ?? path.join(options.appDirectory, 'dist', 'release')
  await mkdir(outputDirectory, { recursive: true })

  const common = { ...options, platform, architecture, hostPlatform, productName, identifier, publisher, copyright, darwinIcon, windowsIcon, outputDirectory, runCommand }
  if (platform === 'darwin') return packageMac(common)
  if (platform === 'win32') {
    try {
      return await packageWindows(common)
    } catch (error) {
      if (!(error instanceof MissingCommandError)) throw error
      console.warn(`Skipping ${options.appName} Windows installer: install NSIS and make makensis available on PATH`)
      console.warn('To download NSIS automatically on Windows, run:\n  npm run release -- --install-nsis')
      return null
    }
  }
  throw new Error(`vuedraw release does not support ${platform} yet`)
}
