import { spawn } from 'node:child_process'
import { existsSync } from 'node:fs'
import { chmod, cp, mkdir, rm, symlink, writeFile } from 'node:fs/promises'
import path from 'node:path'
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
  runCommand?: (command: string, args: string[]) => Promise<void>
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
  }
  const defines = Object.entries(values).map(([key, value]) => `!define ${key} "${nsis(value)}"`).join('\n')
  return `${defines}
Unicode true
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
  SetOutPath "$INSTDIR"
  File "/oname=\${APP_NAME}.exe" "\${APP_EXECUTABLE}"
  WriteUninstaller "$INSTDIR\\Uninstall.exe"
  CreateDirectory "$SMPROGRAMS\\\${PRODUCT_NAME}"
  CreateShortcut "$SMPROGRAMS\\\${PRODUCT_NAME}\\\${PRODUCT_NAME}.lnk" "$INSTDIR\\\${APP_NAME}.exe"
  CreateShortcut "$DESKTOP\\\${PRODUCT_NAME}.lnk" "$INSTDIR\\\${APP_NAME}.exe"
  WriteRegStr HKCU "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\\${PRODUCT_ID}" "DisplayName" "\${PRODUCT_NAME}"
  WriteRegStr HKCU "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\\${PRODUCT_ID}" "DisplayVersion" "\${PRODUCT_VERSION}"
  WriteRegStr HKCU "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\\${PRODUCT_ID}" "Publisher" "\${PUBLISHER}"
  WriteRegStr HKCU "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\\${PRODUCT_ID}" "DisplayIcon" "$INSTDIR\\\${APP_NAME}.exe"
  WriteRegStr HKCU "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\\${PRODUCT_ID}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\\${PRODUCT_ID}" "UninstallString" "$INSTDIR\\Uninstall.exe"
  WriteRegDWORD HKCU "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\\${PRODUCT_ID}" "NoModify" 1
  WriteRegDWORD HKCU "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\\${PRODUCT_ID}" "NoRepair" 1
SectionEnd

Section "Uninstall"
  Delete "$INSTDIR\\\${APP_NAME}.exe"
  Delete "$INSTDIR\\Uninstall.exe"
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
  runCommand: (command: string, args: string[]) => Promise<void>
}

async function packageMac(options: PackagingOptions): Promise<string | null> {
  const appBundle = path.join(options.outputDirectory, `${options.productName}.app`)
  const contents = path.join(appBundle, 'Contents')
  const executableName = path.basename(options.executablePath)
  await rm(appBundle, { recursive: true, force: true })
  await mkdir(path.join(contents, 'MacOS'), { recursive: true })
  await mkdir(path.join(contents, 'Resources'), { recursive: true })
  await writeFile(path.join(contents, 'Info.plist'), `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDevelopmentRegion</key><string>en</string>
  <key>CFBundleDisplayName</key><string>${xml(options.productName)}</string>
  <key>CFBundleExecutable</key><string>${xml(executableName)}</string>
  <key>CFBundleIdentifier</key><string>${xml(options.identifier)}</string>
  <key>CFBundleInfoDictionaryVersion</key><string>6.0</string>
  <key>CFBundleName</key><string>${xml(options.productName)}</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>${xml(options.version)}</string>
  <key>CFBundleVersion</key><string>${xml(options.version)}</string>
  <key>LSMinimumSystemVersion</key><string>11.0</string>
  <key>NSHighResolutionCapable</key><true/>
</dict>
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
    executablePath: options.executablePath,
    outputPath,
  }))
  await options.runCommand('makensis', [scriptPath])
  return outputPath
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
  const outputDirectory = options.outputDirectory ?? path.join(options.appDirectory, 'dist', 'release')
  await mkdir(outputDirectory, { recursive: true })

  const common = { ...options, platform, architecture, hostPlatform, productName, identifier, publisher, outputDirectory, runCommand }
  if (platform === 'darwin') return packageMac(common)
  if (platform === 'win32') {
    try {
      return await packageWindows(common)
    } catch (error) {
      if (!(error instanceof MissingCommandError)) throw error
      console.warn(`Skipping ${options.appName} Windows installer: install NSIS and make makensis available on PATH`)
      return null
    }
  }
  throw new Error(`vuedraw release does not support ${platform} yet`)
}
