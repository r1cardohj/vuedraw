import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vite'

export default defineConfig({
  build: {
    target: 'node22',
    outDir: fileURLToPath(new URL('./dist', import.meta.url)),
    emptyOutDir: true,
    minify: false,
    lib: {
      entry: {
        cli: fileURLToPath(new URL('./src/cli.mjs', import.meta.url)),
        config: fileURLToPath(new URL('./src/config.ts', import.meta.url)),
        'dev-vendor': fileURLToPath(new URL('./src/dev-vendor.js', import.meta.url)),
      },
      formats: ['es'],
    },
    rollupOptions: {
      external: [
        /^node:/,
        'vite',
        '@vue/compiler-sfc',
        '@vue/runtime-core',
        '@vue/reactivity',
        '@vuedraw/core',
        'postcss',
      ],
      output: {
        entryFileNames: '[name].js',
      },
    },
  },
})
