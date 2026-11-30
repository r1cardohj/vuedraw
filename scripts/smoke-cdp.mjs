import { writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

const cdpUrl = process.env.CDP_URL ?? 'http://localhost:9222'
const appUrl = process.env.APP_URL ?? 'http://localhost:5173'
const targets = await fetch(`${cdpUrl}/json`).then((response) => response.json())
const target = targets.find((item) => item.type === 'page')
if (!target) throw new Error('No page target')

const socket = new WebSocket(target.webSocketDebuggerUrl)
await new Promise((resolve, reject) => {
  socket.addEventListener('open', resolve, { once: true })
  socket.addEventListener('error', reject, { once: true })
})

let sequence = 0
const pending = new Map()
const errors = []
const networkErrors = []
socket.addEventListener('message', (event) => {
  const message = JSON.parse(event.data)
  if (message.id) {
    const item = pending.get(message.id)
    pending.delete(message.id)
    if (message.error) item?.reject(new Error(JSON.stringify(message.error)))
    else item?.resolve(message.result)
  }
  if (message.method === 'Runtime.exceptionThrown') errors.push(message.params)
  if (message.method === 'Runtime.consoleAPICalled' && message.params.type === 'error') errors.push(message.params)
  if (message.method === 'Network.loadingFailed') networkErrors.push(message.params)
  if (message.method === 'Network.responseReceived' && message.params.response.status >= 400) networkErrors.push(message.params)
})

function send(method, params = {}) {
  return new Promise((resolve, reject) => {
    const id = ++sequence
    pending.set(id, { resolve, reject })
    socket.send(JSON.stringify({ id, method, params }))
  })
}

const delay = (ms) => new Promise((resolve) => setTimeout(resolve, ms))
await send('Runtime.enable')
await send('Page.enable')
await send('Network.enable')
await send('Emulation.setDeviceMetricsOverride', { width: 800, height: 600, deviceScaleFactor: 1, mobile: false })
await send('Page.navigate', { url: appUrl })
await delay(5000)

const title = await send('Runtime.evaluate', { expression: 'document.title', returnByValue: true })
console.log('title:', title.result.value)
if (title.result.value !== 'VueDraw Counter') throw new Error('Unexpected application title')
const state = await send('Runtime.evaluate', {
  expression: `JSON.stringify({ canvas: { width: document.querySelector('canvas')?.width, height: document.querySelector('canvas')?.height }, resources: performance.getEntriesByType('resource').map((entry) => entry.name) })`,
  returnByValue: true,
})
console.log('state:', state.result.value)
const beforePath = join(tmpdir(), 'vuedraw-before.png')
const afterPath = join(tmpdir(), 'vuedraw-after.png')
const before = await send('Page.captureScreenshot', { format: 'png' })
writeFileSync(beforePath, Buffer.from(before.data, 'base64'))

await send('Input.dispatchMouseEvent', { type: 'mousePressed', x: 400, y: 375, button: 'left', clickCount: 1 })
await send('Input.dispatchMouseEvent', { type: 'mouseReleased', x: 400, y: 375, button: 'left', clickCount: 1 })
await delay(1000)
const after = await send('Page.captureScreenshot', { format: 'png' })
const afterImage = Buffer.from(after.data, 'base64')
writeFileSync(afterPath, afterImage)
if (afterImage.equals(Buffer.from(before.data, 'base64'))) {
  throw new Error('Counter did not change after clicking')
}
console.log('screenshots:', beforePath, afterPath)
console.log('network errors:', JSON.stringify(networkErrors, null, 2))
console.log('browser errors:', errors.length)
if (errors.length) console.log(JSON.stringify(errors, null, 2))
socket.close()
if (networkErrors.length || errors.length) process.exitCode = 1
