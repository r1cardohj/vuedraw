// Minimal CDP driver: node scripts/wasm-cdp.mjs <nav|eval|shot|click|smoke> ...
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

async function evaluate(cdp, expression) {
  const response = await cdp.call('Runtime.evaluate', {
    expression,
    awaitPromise: true,
    returnByValue: true,
  })
  if (response.error || response.result.exceptionDetails) {
    throw new Error(JSON.stringify(response.error ?? response.result.exceptionDetails))
  }
  return response.result.result.value
}

async function waitForEvaluation(cdp, expression) {
  const deadline = Date.now() + 30_000
  while (Date.now() < deadline) {
    if (await evaluate(cdp, expression)) return
    await sleep(50)
  }
  const state = await evaluate(cdp, `({
    status: document.querySelector('#status')?.textContent,
    textRuns: globalThis.__vuedrawTextRuns,
  })`)
  throw new Error(`timed out waiting for ${expression}: ${JSON.stringify(state)}`)
}

async function click(cdp, x, y) {
  await cdp.call('Input.dispatchMouseEvent', { type: 'mouseMoved', x, y })
  await sleep(50)
  await cdp.call('Input.dispatchMouseEvent', { type: 'mousePressed', x, y, button: 'left', clickCount: 1 })
  await sleep(50)
  await cdp.call('Input.dispatchMouseEvent', { type: 'mouseReleased', x, y, button: 'left', clickCount: 1 })
}

async function waitForEndpoint(url) {
  // Headless Chrome on GitHub runners can take >10s before CDP is reachable.
  const deadline = Date.now() + 30_000
  while (Date.now() < deadline) {
    try {
      const response = await fetch(url)
      if (response.ok) return
    } catch {}
    await sleep(100)
  }
  throw new Error(`endpoint is not ready: ${url}`)
}

async function smoke() {
  const url = 'http://127.0.0.1:8791/?app=counter'
  await Promise.all([
    waitForEndpoint(`${base}/json/version`),
    waitForEndpoint('http://127.0.0.1:8791/index.html'),
  ])
  const response = await fetch(`${base}/json/new?about:blank`, { method: 'PUT' })
  if (!response.ok) throw new Error(`create browser target: ${response.status}`)
  const target = await response.json()
  const cdp = await connect(target.webSocketDebuggerUrl)
  try {
    await cdp.call('Page.enable')
    await cdp.call('Page.addScriptToEvaluateOnNewDocument', {
      source: `
        globalThis.__vuedrawTextRuns = [];
        const fillText = CanvasRenderingContext2D.prototype.fillText;
        CanvasRenderingContext2D.prototype.fillText = function(text, x, y, ...rest) {
          if (this.canvas.id === 'vuedraw') {
            globalThis.__vuedrawTextRuns.push({ text: String(text), x, y });
          }
          return fillText.call(this, text, x, y, ...rest);
        };
      `,
    })
    await cdp.call('Page.navigate', { url })
    await waitForEvaluation(cdp, `
      globalThis.__vuedrawTextRuns?.some((run) => run.text === 'js/wasm') &&
      globalThis.__vuedrawTextRuns.some((run) => run.text === '0') &&
      globalThis.__vuedrawTextRuns.some((run) => run.text === '+1')
    `)
    const point = await evaluate(cdp, `(() => {
      const run = globalThis.__vuedrawTextRuns.findLast((run) => run.text === '+1');
      const rect = document.getElementById('vuedraw').getBoundingClientRect();
      return { x: rect.left + run.x + 4, y: rect.top + run.y - 10 };
    })()`)
    await click(cdp, point.x, point.y)
    await waitForEvaluation(cdp, `globalThis.__vuedrawTextRuns.some((run) => run.text === '1')`)
    console.log('WASM smoke passed: startup native invocation and Counter click')
  } finally {
    cdp.close()
  }
}

if (command === 'nav') {
  await fetch(`${base}/json/new?${encodeURIComponent(args[0])}`, { method: 'PUT' })
  console.log('navigated')
  process.exit(0)
}

if (command === 'smoke') {
  await smoke()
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
    await click(cdp, x, y)
    console.log(`clicked ${x},${y}`)
  }
} finally {
  cdp.close()
}
