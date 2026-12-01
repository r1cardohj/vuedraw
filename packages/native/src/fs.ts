import { invoke } from './invoke'

export type FileBase = 'appData' | 'cwd' | 'absolute'
export type FileEncoding = 'utf8' | 'base64'

export interface FileOptions {
  base?: FileBase
}

export interface ReadFileOptions extends FileOptions {
  encoding?: FileEncoding
}

export type WriteFileOptions = ReadFileOptions

export interface DirectoryEntry {
  name: string
  isDirectory: boolean
}

export async function readFile(path: string, options: ReadFileOptions = {}): Promise<string> {
  const result = await invoke<{ data: string }>('fs.readFile', {
    path,
    base: options.base ?? 'appData',
    encoding: options.encoding ?? 'utf8',
  })
  return result.data
}

export async function writeFile(path: string, data: string, options: WriteFileOptions = {}): Promise<void> {
  await invoke('fs.writeFile', {
    path,
    data,
    base: options.base ?? 'appData',
    encoding: options.encoding ?? 'utf8',
  })
}

export function readDirectory(path: string, options: FileOptions = {}): Promise<DirectoryEntry[]> {
  return invoke('fs.readDirectory', { path, base: options.base ?? 'appData' })
}

export async function mkdir(path: string, options: FileOptions = {}): Promise<void> {
  await invoke('fs.mkdir', { path, base: options.base ?? 'appData' })
}

export async function remove(path: string, options: FileOptions = {}): Promise<void> {
  await invoke('fs.remove', { path, base: options.base ?? 'appData' })
}

export function exists(path: string, options: FileOptions = {}): Promise<boolean> {
  return invoke('fs.exists', { path, base: options.base ?? 'appData' })
}
