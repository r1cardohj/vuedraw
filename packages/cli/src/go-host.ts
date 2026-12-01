import { spawn } from 'node:child_process'
import { existsSync } from 'node:fs'
import path from 'node:path'

function runGo(cwd: string, args: string[]): Promise<void> {
  return new Promise((resolve, reject) => {
    const child = spawn('go', args, { cwd, stdio: 'inherit' })
    child.once('error', reject)
    child.once('exit', (code, signal) => {
      if (code === 0) resolve()
      else reject(new Error(`go exited with ${signal ?? `code ${code}`}`))
    })
  })
}

export async function buildGoHost(appDirectory: string, executablePath: string, release: boolean): Promise<void> {
  if (!existsSync(path.join(appDirectory, 'go.mod'))) {
    throw new Error('Host mode "go" requires a go.mod in the application root (see the scaffolded main.go and commands.go)')
  }
  await runGo(appDirectory, ['mod', 'tidy'])
  const args = ['build']
  if (release) {
    const linkerFlags = process.platform === 'win32' ? '-s -w -H=windowsgui' : '-s -w'
    args.push('-trimpath', `-ldflags=${linkerFlags}`)
  }
  args.push('-o', executablePath, '.')
  await runGo(appDirectory, args)
}
