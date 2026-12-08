import { mkdtemp, mkdir, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import vm from 'node:vm'
import vue from '@vitejs/plugin-vue'
import { nextTick } from '@vue/runtime-core'
import { build } from 'vite'
import { expect, it } from 'vitest'
import type { RollupWatcher, RollupWatcherEvent } from 'rollup'
import type { NativeFrameInput, NativeTreePatch } from '@vuedraw/renderer-interface'
import { applyNativeTreePatch } from '../../core/src/native'
import { findNativeText, nativeText } from '../../core/test/helpers'
import { vuedrawHmr, vuedrawStyles } from '../src/vite-plugin'

const repositoryRoot = fileURLToPath(new URL('../../../', import.meta.url))
const packagePath = (name: string) => path.join(repositoryRoot, 'packages', name)

interface DesktopDispatcher {
  dispatchPointer(type: string, x: number, y: number, targetId?: number): void
}

const renderedText = nativeText

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
  await nextTick()
}

it('preserves SFC state and events across watch rebuilds', async () => {
  const fixture = await mkdtemp(path.join(tmpdir(), 'vuedraw-sfc-hmr-'))
  const sourceDirectory = path.join(fixture, 'src')
  const bundlePath = path.join(fixture, 'dist', 'app.js')
  const appPath = path.join(sourceDirectory, 'App.vue')
  const childPath = path.join(sourceDirectory, 'CounterValue.vue')
  await mkdir(sourceDirectory, { recursive: true })

  let childSource = `<template>\n  <Text class="count">{{ count }}</Text>\n</template>\n\n<script setup lang="ts">\ndefineProps<{ count: number }>()\nglobalThis.__childSetups = (globalThis.__childSetups ?? 0) + 1\n</script>\n\n<style>\n.count { color: #2563eb; border-width: 1px; border-color: #ffffff66; }\n</style>\n`
  let appSource = `<template>\n  <View>\n    <Text>Root</Text>\n    <CounterValue :count="count" />\n    <Button @click="count += 1">+1</Button>\n  </View>\n</template>\n\n<script setup lang="ts">\nimport { ref } from '@vuedraw/core'\nimport CounterValue from './CounterValue.vue'\n\nconst count = ref(0)\n</script>\n`

  await writeFile(path.join(sourceDirectory, 'CounterValue.vue'), childSource)
  await writeFile(appPath, appSource)
  await writeFile(path.join(sourceDirectory, 'main.ts'), `
import { VuedrawComponents } from '@vuedraw/components'
import { bootstrapApp, createApp } from '@vuedraw/core'
import { createDesktopHost } from '@vuedraw/renderer-desktop'
import App from './App.vue'

bootstrapApp(() => {
  const app = createApp(App, createDesktopHost())
  app.use(VuedrawComponents)
  return app
})
`)

  let watcher: RollupWatcher | undefined
  try {
    watcher = await build({
      configFile: false,
      root: fixture,
      logLevel: 'silent',
      mode: 'development',
      define: {
        'process.env.NODE_ENV': JSON.stringify('development'),
      },
      plugins: [vuedrawStyles(), vue(), vuedrawHmr()],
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
        outDir: path.dirname(bundlePath),
        emptyOutDir: true,
        lib: {
          entry: path.join(sourceDirectory, 'main.ts'),
          name: 'VueDrawHmrTest',
          formats: ['iife'],
          fileName: () => 'app.js',
        },
        watch: {},
      },
    }) as RollupWatcher

    const nextBuild = () => new Promise<void>((resolve, reject) => {
      const onEvent = (event: RollupWatcherEvent) => {
        if (event.code === 'BUNDLE_END') {
          watcher?.off('event', onEvent)
          if (event.result) void event.result.close().then(resolve, reject)
          else resolve()
        } else if (event.code === 'ERROR') {
          watcher?.off('event', onEvent)
          reject(event.error)
        }
      }
      watcher?.on('event', onEvent)
    })
    const rebuild = async (file: string, source: string): Promise<string> => {
      const pending = nextBuild()
      await writeFile(file, source)
      await pending
      const bundle = await readFile(bundlePath, 'utf-8')
      expect(bundle.startsWith('//# vuedraw-hmr {"fullReload":false}')).toBe(true)
      return bundle
    }

    await nextBuild()
    const frames: NativeFrameInput[] = []
    const context = vm.createContext({
      __vuedrawNative: {
        getViewport: () => JSON.stringify({ width: 800, height: 600 }),
        measureText: (text: string, fontSize: number) => JSON.stringify({
          width: text.length * fontSize / 2,
          height: fontSize * 1.2,
        }),
        renderTree: (frame: string) => { frames.push(JSON.parse(frame) as NativeFrameInput) },
        patchTree: (patch: string) => {
          const previous = frames.at(-1)
          if (!previous) throw new Error('patchTree called before renderTree')
          frames.push(applyNativeTreePatch(previous, JSON.parse(patch) as NativeTreePatch))
        },
        log: () => {},
      },
    }) as vm.Context & { __vuedrawDesktop: DesktopDispatcher; __childSetups: number }
    const evaluate = (source: string) => vm.runInContext(source, context)
    const expectText = async (value: string) => {
      await expect.poll(() => renderedText(frames.at(-1)), { interval: 5, timeout: 10000 }).toContain(value)
    }
    const click = async () => {
      const button = findNativeText(frames.at(-1), '+1')
      expect(button).toBeDefined()
      for (const type of ['pointerdown', 'pointerup', 'click']) {
        context.__vuedrawDesktop.dispatchPointer(type, 0, 0, button!.id)
      }
      await flushRender()
    }

    evaluate(await readFile(bundlePath, 'utf-8'))
    await click()
    await expectText('1')
    expect(context.__childSetups).toBe(1)

    childSource = childSource.replace('{{ count }}', 'Child: {{ count }}')
    evaluate(await rebuild(childPath, childSource))
    await expectText('Child: 1')
    await click()
    await expectText('Child: 2')

    appSource = appSource.replace('Root</Text>', 'Root hot</Text>')
    evaluate(await rebuild(appPath, appSource))
    await expectText('Root hot')
    await expectText('Child: 2')
    await click()
    await expectText('Child: 3')

    childSource = childSource.replace('#2563eb', '#dc2626')
    evaluate(await rebuild(childPath, childSource))
    await expectText('Child: 3')
    expect(findNativeText(frames.at(-1), 'Child: 3')?.style.color).toBe('#dc2626')
    expect(findNativeText(frames.at(-1), 'Child: 3')?.style.borderWidth).toBe(1)
    expect(findNativeText(frames.at(-1), 'Child: 3')?.style.borderColor).toBe('#ffffff66')
    expect(context.__childSetups).toBe(1)
    await click()
    await expectText('Child: 4')

    childSource = childSource.replace('\n<style>\n.count { color: #dc2626; border-width: 1px; border-color: #ffffff66; }\n</style>\n', '')
    evaluate(await rebuild(childPath, childSource))
    await flushRender()
    expect(findNativeText(frames.at(-1), 'Child: 4')?.style.color).toBe('#111827')
    expect(context.__childSetups).toBe(1)
    await click()
    await expectText('Child: 5')

    appSource = appSource.replace('const count = ref(0)', 'const count = ref(0)\nconst scriptRevision = 1')
    evaluate(await rebuild(appPath, appSource))
    await expectText('Child: 0')
    expect(context.__childSetups).toBe(2)
    await click()
    await expectText('Child: 1')

    const failedBuild = nextBuild()
    await writeFile(appPath, appSource.replace('</View>', ''))
    await expect(failedBuild).rejects.toThrow()

    evaluate(await rebuild(appPath, appSource))
    await expectText('Child: 1')
    await click()
    await expectText('Child: 2')
  } finally {
    if (watcher) await watcher.close()
    await rm(fixture, { recursive: true, force: true })
  }
}, 45_000)
