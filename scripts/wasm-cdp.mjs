// Minimal CDP driver for the WASM spike: node scripts/wasm-cdp.mjs <nav|eval|shot|click> ...
import { writeFileSync } from 'node:fs'

const port = process.env.CDP_PORT || '9555'
const base = `http://127.0.0.1:${port}`
const [command, ...args] = process.argv.slice(2)

async function pageSocket() {
  const targets = await (await fetch(`${base}/json/list`)).json()
  const page = targets.find((t) => t.type === 'page' && t.url.includes('localhost:8791'))
  if (!page) throw new Error('no vuedraw page; run nav first')
  return page.webSocketDebuggerUrl
}

async function connect(url) {
  const ws = new WebSocket(url)
  await new Promise((resolve, reject) => {
    ws.onopen = resolve
    ws.onerror = reject
  })
  let nextId = 1
  const pending = new Map()
  ws.onmessage = (event) => {
    const message = JSON.parse(event.data)
    if (message.id && pending.has(message.id)) {
      pending.get(message.id)(message)
      pending.delete(message.id)
    }
  }
  return {
    call(method, params = {}) {
      return new Promise((resolve) => {
        const id = nextId++
        pending.set(id, resolve)
        ws.send(JSON.stringify({ id, method, params }))
      })
    },
    close() { ws.close() },
  }
}

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))

if (command === 'nav') {
  await fetch(`${base}/json/new?${encodeURIComponent(args[0])}`, { method: 'PUT' })
  console.log('navigated')
  process.exit(0)
}

const cdp = await connect(await pageSocket())
try {
  if (command === 'eval') {
    const result = await cdp.call('Runtime.evaluate', {
      expression: args.join(' '),
      awaitPromise: true,
      returnByValue: true,
    })
    console.log(JSON.stringify(result.result ?? result, null, 2))
  } else if (command === 'shot') {
    await cdp.call('Page.enable')
    await sleep(100)
    const result = await cdp.call('Page.captureScreenshot', { format: 'png' })
    writeFileSync(args[0], Buffer.from(result.result.data, 'base64'))
    console.log(args[0])
  } else if (command === 'click') {
    const [x, y] = args.map(Number)
    await cdp.call('Input.dispatchMouseEvent', { type: 'mouseMoved', x, y })
    await sleep(50)
    await cdp.call('Input.dispatchMouseEvent', { type: 'mousePressed', x, y, button: 'left', clickCount: 1 })
    await sleep(50)
    await cdp.call('Input.dispatchMouseEvent', { type: 'mouseReleased', x, y, button: 'left', clickCount: 1 })
    console.log(`clicked ${x},${y}`)
  }
} finally {
  cdp.close()
}
