import { defineClientConfig } from 'vuepress/client'
import WasmDemo from './components/WasmDemo.vue'

export default defineClientConfig({
  enhance({ app }) {
    app.component('WasmDemo', WasmDemo)
  },
})
