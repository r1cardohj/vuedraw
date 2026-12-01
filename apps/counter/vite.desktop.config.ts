import { fileURLToPath, URL } from 'node:url'
import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'
import { vuedrawStyles } from '../../build/vite-plugin-vuedraw'

const appPath = (path: string) => fileURLToPath(new URL(path, import.meta.url))
const packagePath = (path: string) => fileURLToPath(new URL(`../../packages/${path}`, import.meta.url))

export default defineConfig(({ mode }) => ({
  root: appPath('./'),
  plugins: [vuedrawStyles(), vue()],
  define: {
    'process.env.NODE_ENV': JSON.stringify(mode === 'production' ? 'production' : 'development'),
  },
  resolve: {
    alias: {
      vue: '@vue/runtime-core',
      '@vuedraw/core': packagePath('core/src/index.ts'),
      '@vuedraw/components': packagePath('components/src/index.ts'),
      '@vuedraw/renderer-desktop': packagePath('renderer-desktop/src/index.ts'),
      '@vuedraw/renderer-interface': packagePath('renderer-interface/src/index.ts'),
    },
    dedupe: ['@vue/runtime-core', '@vue/reactivity'],
  },
  build: {
    target: 'es2020',
    outDir: appPath('dist/desktop'),
    emptyOutDir: true,
    lib: {
      entry: appPath('src/main.ts'),
      name: 'VueDraw',
      formats: ['iife'],
      fileName: () => 'app.js',
    },
  },
}))
