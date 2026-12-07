import { fileURLToPath, URL } from 'node:url'
import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'
import { vuedrawStyles } from '@vuedraw/cli/config'

const appPath = (path: string) => fileURLToPath(new URL(path, import.meta.url))

export default defineConfig({
  plugins: [vuedrawStyles(), vue()],
  define: {
    'process.env.NODE_ENV': JSON.stringify('production'),
  },
  resolve: {
    alias: {
      vue: '@vue/runtime-core',
    },
    dedupe: ['@vue/runtime-core', '@vue/reactivity'],
  },
  build: {
    target: 'es2020',
    outDir: appPath('../wasm/bundles'),
    emptyOutDir: false,
    lib: {
      entry: appPath('main.ts'),
      name: 'VueDrawDemos',
      formats: ['iife'],
      fileName: () => 'demos.js',
    },
  },
})
