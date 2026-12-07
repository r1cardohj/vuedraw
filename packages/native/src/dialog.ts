import { invoke } from './invoke'

export interface DialogFilter {
  name: string
  extensions: string[]
}

export interface DialogOptions {
  title?: string
  defaultPath?: string
  filters?: DialogFilter[]
  multiple?: boolean
}

export interface DialogResult {
  canceled: boolean
  paths?: string[]
}

export function openFile(options: DialogOptions = {}): Promise<DialogResult> {
  return invoke<DialogResult>('dialog.openFile', options)
}

export function saveFile(options: DialogOptions = {}): Promise<DialogResult> {
  return invoke<DialogResult>('dialog.saveFile', options)
}

export function openDirectory(options: DialogOptions = {}): Promise<DialogResult> {
  return invoke<DialogResult>('dialog.openDirectory', options)
}
