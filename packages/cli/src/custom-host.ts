import { spawn } from 'node:child_process'
import { existsSync } from 'node:fs'
import { cp, mkdir, readFile, rm, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const repositoryRoot = fileURLToPath(new URL(/* @vite-ignore */ '../../../', import.meta.url))

function sourceDirectories(): { desktop: string; native: string } {
  const packagedDesktop = fileURLToPath(new URL(/* @vite-ignore */ './go/desktop', import.meta.url))
  const packagedNative = fileURLToPath(new URL(/* @vite-ignore */ './go/native', import.meta.url))
  if (existsSync(packagedDesktop) && existsSync(packagedNative)) {
    return { desktop: packagedDesktop, native: packagedNative }
  }
  return {
    desktop: path.join(repositoryRoot, 'desktop'),
    native: path.join(repositoryRoot, 'native'),
  }
}

function runGo(cwd: string, output: string): Promise<void> {
  return new Promise((resolve, reject) => {
    const child = spawn('go', ['build', '-trimpath', '-ldflags=-s -w', '-o', output, '.'], { cwd, stdio: 'inherit' })
    child.once('error', reject)
    child.once('exit', (code, signal) => {
      if (code === 0) resolve()
      else reject(new Error(`go exited with ${signal ?? `code ${code}`}`))
    })
  })
}

export async function buildCustomHost(appDirectory: string, executablePath: string): Promise<void> {
  const sources = sourceDirectories()
  if (!existsSync(path.join(sources.desktop, 'go.mod'))) {
    throw new Error('Custom native commands require the VueDraw Go host source')
  }
  const nativeDirectory = path.join(appDirectory, 'native')
  const moduleFile = await readFile(path.join(nativeDirectory, 'go.mod'), 'utf-8')
  const moduleName = moduleFile.match(/^module\s+(\S+)/m)?.[1]
  if (!moduleName) throw new Error(`Missing module declaration in ${path.join(nativeDirectory, 'go.mod')}`)

  const work = path.join(appDirectory, 'node_modules', '.vuedraw', 'custom-host')
  const desktopDirectory = path.join(work, 'desktop')
  await rm(work, { recursive: true, force: true })
  await mkdir(desktopDirectory, { recursive: true })
  await cp(sources.desktop, desktopDirectory, {
    recursive: true,
    filter: (source) => !source.endsWith('desktop.exe'),
  })
  await cp(sources.native, path.join(work, 'native'), { recursive: true })
  await writeFile(path.join(desktopDirectory, 'user_commands.go'), `package main\n\nimport _ ${JSON.stringify(moduleName)}\n`)
  await writeFile(path.join(desktopDirectory, 'go.mod'),
    `${await readFile(path.join(desktopDirectory, 'go.mod'), 'utf-8')}\nrequire ${moduleName} v0.0.0\nreplace ${moduleName} => ${nativeDirectory.replace(/\\/g, '/')}\n`,
  )
  await runGo(desktopDirectory, executablePath)
}
