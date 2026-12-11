import { mount } from './presenter.js'

const status = document.querySelector('#status')
const name = new URLSearchParams(location.search).get('app') || 'counter'
document.title = `VueDraw WASM — ${name}`

mount('vuedraw', `bundles/${name}.js`)
  .then(() => {
    status.textContent = `running: ${name} — moejs + internal/ui on WASM, Canvas2D presenter`
  })
  .catch((error) => {
    status.textContent = `boot failed: ${error}`
    console.error(error)
  })
