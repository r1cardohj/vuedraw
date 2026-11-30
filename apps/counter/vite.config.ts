import { fileURLToPath, URL } from 'node:url'
import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'
import { vuedrawStyles } from '../../build/vite-plugin-vuedraw'

const packagePath = (path: string) => fileURLToPath(new URL(`../../packages/${path}`, import.meta.url))

export default defineConfig({
  plugins: [vuedrawStyles(), vue()],
  resolve: {
    alias: {
      '@vuedraw/core': packagePath('core/src/index.ts'),
      '@vuedraw/components': packagePath('components/src/index.ts'),
      '@vuedraw/renderer-canvaskit': packagePath('renderer-canvaskit/src/index.ts'),
      '@vuedraw/renderer-interface': packagePath('renderer-interface/src/index.ts'),
    },
    dedupe: ['vue', '@vue/runtime-core', '@vue/reactivity'],
  },
  build: {
    target: 'es2022',
  },
})
