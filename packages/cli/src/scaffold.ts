import { existsSync } from 'node:fs'
import { mkdir, readdir, rm, stat, writeFile } from 'node:fs/promises'
import path from 'node:path'

export interface ScaffoldResult {
  directory: string
  packageName: string
}

function normalizePackageName(value: string): string {
  const name = value.trim().toLowerCase().replace(/[^a-z0-9._-]+/g, '-').replace(/^[._-]+|[._-]+$/g, '')
  if (!name) throw new Error(`Invalid application name: ${value}`)
  return name
}

function templateFiles(packageName: string, version: string): Record<string, string> {
  return {
    '.gitignore': 'node_modules/\ndist/\n',
    'vuedraw.config.json': '{\n  "native": false\n}\n',
    'README.md': `# ${packageName}\n\n\`\`\`bash\nnpm install\nnpm run dev\n\`\`\`\n\n## Native commands\n\n\`native/commands.go\` contains an \`app.echo\` example. Custom commands are disabled by default and do not require Go. Set \`"native": true\` in \`vuedraw.config.json\` to build them into a custom host, then install Go 1.26 or newer.\n`,
    'package.json': `${JSON.stringify({
      name: packageName,
      version: '0.0.0',
      private: true,
      type: 'module',
      scripts: {
        dev: 'vuedraw dev',
        build: 'vuedraw build',
        typecheck: 'vue-tsc --noEmit',
      },
      dependencies: {
        '@vuedraw/components': version,
        '@vuedraw/core': version,
        '@vuedraw/native': version,
        '@vuedraw/renderer-desktop': version,
        vue: '^3.5.0',
      },
      devDependencies: {
        '@vuedraw/cli': version,
        '@vitejs/plugin-vue': '^6.0.0',
        '@types/node': '^26.6.11',
        '@vue/compiler-sfc': '^3.5.0',
        typescript: '^5.8.0',
        vite: '^7.0.0',
        'vue-tsc': '^3.0.0',
      },
    }, null, 2)}\n`,
    'tsconfig.json': `${JSON.stringify({
      compilerOptions: {
        target: 'ES2022',
        module: 'ESNext',
        moduleResolution: 'Bundler',
        strict: true,
        noUncheckedIndexedAccess: true,
        esModuleInterop: true,
        skipLibCheck: true,
        isolatedModules: true,
        allowImportingTsExtensions: true,
        useDefineForClassFields: true,
        lib: ['ES2022', 'DOM', 'DOM.Iterable'],
        types: ['vite/client', 'node'],
        noEmit: true,
      },
      include: ['src/**/*.ts', 'src/**/*.vue'],
    }, null, 2)}\n`,
    'vite.desktop.config.ts': `import { fileURLToPath, URL } from 'node:url'
import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'
import { vuedrawStyles } from '@vuedraw/cli/config'

const appPath = (path: string) => fileURLToPath(new URL(path, import.meta.url))

export default defineConfig(({ mode }) => ({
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
`,
    'native/go.mod': `module ${packageName}/native

go 1.26.0

require github.com/r1cardohj/vuedraw/native v0.0.0
`,
    'native/commands.go': `package app

import (
  "context"
  "encoding/json"

  "github.com/r1cardohj/vuedraw/native"
)

type echoRequest struct {
  Message string \`json:"message"\`
}

func init() {
  native.Register("app.echo", func(ctx context.Context, payload json.RawMessage) (json.RawMessage, error) {
    var request echoRequest
    if err := json.Unmarshal(payload, &request); err != nil {
      return nil, err
    }
    return json.Marshal(map[string]string{"message": request.Message})
  })
}
`,
    'src/components.d.ts': `import type { Button, Input, Text, View } from '@vuedraw/components'

declare module 'vue' {
  export interface GlobalComponents {
    View: typeof View
    Text: typeof Text
    Button: typeof Button
    Input: typeof Input
  }
}

export {}
`,
    'src/main.ts': `import { VuedrawComponents } from '@vuedraw/components'
import { bootstrapApp, createApp } from '@vuedraw/core'
import { createDesktopHost } from '@vuedraw/renderer-desktop'
import App from './App.vue'

bootstrapApp(() => {
  const app = createApp(App, createDesktopHost())
  app.use(VuedrawComponents)
  return app
})
`,
    'src/CounterValue.vue': `<template>
  <Text class="count">{{ count }}</Text>
</template>

<script setup lang="ts">
defineProps<{
  count: number
}>()
</script>
`,
    'src/App.vue': `<template>
  <View class="container">
    <Text class="title">${packageName}</Text>
    <CounterValue :count="count" />
    <Button class="increment" @click="count += 1">+1</Button>
  </View>
</template>

<script setup lang="ts">
import { ref } from '@vuedraw/core'
import CounterValue from './CounterValue.vue'

const count = ref(0)
</script>

<style>
.container {
  width: 100%;
  height: 100%;
  padding: 32px;
  background-color: #f3f4f6;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 20px;
}
.title { color: #111827; font-size: 28px; font-weight: 600; }
.count { color: #2563eb; font-size: 64px; font-weight: 600; }
.increment {
  padding-top: 14px;
  padding-right: 28px;
  padding-bottom: 14px;
  padding-left: 28px;
  background-color: #2563eb;
  border-radius: 10px;
  color: #ffffff;
  font-size: 20px;
}
</style>
`,
  }
}

async function validateTarget(directory: string, requireEmpty: boolean): Promise<void> {
  try {
    const info = await stat(directory)
    if (!info.isDirectory()) throw new Error(`Target is not a directory: ${directory}`)
    if (requireEmpty && (await readdir(directory)).length > 0) {
      throw new Error(`Target directory is not empty: ${directory}`)
    }
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code !== 'ENOENT') throw error
  }
}

async function scaffold(directory: string, packageName: string, version: string, requireEmpty: boolean): Promise<ScaffoldResult> {
  const target = path.resolve(directory)
  await validateTarget(target, requireEmpty)
  const files = templateFiles(packageName, version)
  for (const file of Object.keys(files)) {
    if (existsSync(path.join(target, file))) throw new Error(`Refusing to overwrite ${path.join(target, file)}`)
  }

  const targetExisted = existsSync(target)
  const sourceExisted = existsSync(path.join(target, 'src'))
  const created: string[] = []
  try {
    for (const [file, contents] of Object.entries(files)) {
      const destination = path.join(target, file)
      await mkdir(path.dirname(destination), { recursive: true })
      await writeFile(destination, contents, { flag: 'wx' })
      created.push(destination)
    }
  } catch (error) {
    await Promise.all(created.map((file) => rm(file, { force: true })))
    if (!sourceExisted) await rm(path.join(target, 'src'), { recursive: true, force: true })
    if (!targetExisted) await rm(target, { recursive: true, force: true })
    throw error
  }
  return { directory: target, packageName }
}

export async function createNewApplication(cwd: string, name: string, version: string): Promise<ScaffoldResult> {
  if (!name || name.includes('/') || name.includes('\\')) throw new Error('Usage: vuedraw new <name>')
  return scaffold(path.resolve(cwd, name), normalizePackageName(name), version, true)
}

export async function initApplication(cwd: string, directory: string | undefined, version: string): Promise<ScaffoldResult> {
  const target = path.resolve(cwd, directory || '.')
  return scaffold(target, normalizePackageName(path.basename(target)), version, false)
}
