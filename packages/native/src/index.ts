export * from './fs'
export * from './fetch'
export * from './dialog'
export * from './menu'
export * from './tray'
export * from './window'
export { invoke } from './invoke'
import { invoke } from './invoke'

export interface OperatingSystemInfo {
  platform: string
  architecture: string
}

export function getOperatingSystemInfo(): Promise<OperatingSystemInfo> {
  return invoke<OperatingSystemInfo>('os.getInfo')
}
