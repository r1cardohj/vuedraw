import { createRequire } from 'node:module'
import { existsSync } from 'node:fs'
import path from 'node:path'

const require = createRequire(import.meta.url)

const hostPackages: Record<string, string> = {
  'win32-x64': '@vuedraw/host-win32-x64',
}

export function hostPackageName(platform = process.platform, arch = process.arch): string | null {
  return hostPackages[`${platform}-${arch}`] ?? null
}

export function resolvePrebuiltHost(
  platform = process.platform,
  arch = process.arch,
  resolve: (id: string) => string = require.resolve,
): string | null {
  const packageName = hostPackageName(platform, arch)
  if (!packageName) return null
  try {
    const packageJson = resolve(`${packageName}/package.json`)
    const executable = platform === 'win32' ? 'vuedraw-host.exe' : 'vuedraw-host'
    const host = path.join(path.dirname(packageJson), 'bin', executable)
    return existsSync(host) ? host : null
  } catch {
    return null
  }
}
