import { cp, mkdir, rm } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const repositoryRoot = fileURLToPath(new URL('../../../', import.meta.url))
const output = fileURLToPath(new URL('../dist/go', import.meta.url))
await rm(output, { recursive: true, force: true })
await mkdir(output, { recursive: true })
await cp(path.join(repositoryRoot, 'desktop'), path.join(output, 'desktop'), {
  recursive: true,
  filter: (source) => !source.endsWith('desktop.exe'),
})
await cp(path.join(repositoryRoot, 'native'), path.join(output, 'native'), { recursive: true })
