import { chmodSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vite'

const distDirectory = fileURLToPath(new URL('./dist', import.meta.url))

export default defineConfig({
  plugins: [
    {
      name: 'vuedraw-cli-executable',
      closeBundle() {
        chmodSync(fileURLToPath(new URL('./dist/cli.js', import.meta.url)), 0o755)
      },
    },
  ],
  build: {
    target: 'node22',
    outDir: distDirectory,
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
