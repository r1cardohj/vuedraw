import { fileURLToPath, URL } from 'node:url'
import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'
import { vuedrawStyles } from '@vuedraw/cli/config'

const appPath = (path: string) => fileURLToPath(new URL(path, import.meta.url))

export default defineConfig(({ mode }) => ({
  root: appPath('./'),
  plugins: [vuedrawStyles(), vue()],
  define: {
    'process.env.NODE_ENV': JSON.stringify(mode === 'production' ? 'production' : 'development'),
  },
  resolve: {
    alias: {
      vue: '@vue/runtime-core',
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
