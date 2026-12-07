import { invoke } from './invoke'

/** Bring the main application window to the front (restore if minimized). */
export function showWindow(): Promise<void> {
  return invoke('window.show')
}

/** Quit the application: tear down tray/window and exit the host run loop. */
export function quitApp(): Promise<void> {
  return invoke('app.quit')
}
