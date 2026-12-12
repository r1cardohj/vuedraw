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
    '.gitignore': 'node_modules/\ndist/\nvuedraw_embed_gen.go\nvuedraw_native_gen.go\n',
    'README.md': `# ${packageName}\n\nRequires Node.js 22+ and Go 1.26+.\n\n\`\`\`bash\nnpm install\nnpm run dev\n\`\`\`\n\n## Build\n\n\`npm run build\` creates one standalone executable with the bundle embedded through Go. Use \`npm run build -- --split\` to keep \`app.js\` next to the executable. Default builds are interpreter-only; \`npm run build -- --jit\` links experimental moejs JIT (\`-tags moejs_jit\`) with JIT on in that binary. Set \`moejs.jit\` in \`vuedraw.config.json\` to make JIT the project default for \`dev\`, \`build\` and \`release\`; \`--jit\` / \`--no-jit\` override it. Changing it requires restarting \`npm run dev\` so the Go host is rebuilt.\n\n## Release installer\n\n\`npm run release\` builds a standalone application and creates installers under \`dist/release/<os>-<arch>\`. Use \`npm run release -- --jit\` for a JIT-capable binary under \`dist/release/<os>-<arch>-jit\` (ship both by running release twice, e.g. \`--no-jit\` and \`--jit\` when \`moejs.jit\` is true). Use \`npm run release -- --platform darwin/arm64,darwin/amd64,windows/amd64,windows/arm64\` to cross-compile. DMGs are created only on macOS. Windows installers are created on any host with NSIS \`makensis\` on PATH; otherwise the executable is kept and the installer is skipped with a note. On Windows, \`npm run release -- --install-nsis\` downloads NSIS automatically when it is missing. Set \`release.name\`, \`release.identifier\`, \`release.publisher\`, \`release.version\`, \`release.copyright\`, and platform-specific \`release.icon\` paths in \`vuedraw.config.json\` to customize installer metadata. Releases use the VueDraw logo by default, including the icon embedded in Windows build and release executables and shown by their windows. Use \`npm run release -- --version 1.2.3\` to override the configured version.\n\n## Window\n\nEdit \`vuedraw.config.json\` to set the initial title and size. Explicit non-zero \`vuedraw.Options\` fields in \`main.go\` take precedence.\n\n## Native commands\n\nEnable the optional \`fs\`, \`http\`, and \`markdown\` APIs through \`native.features\` in \`vuedraw.config.json\`; they are disabled by default. \`http\` also allows \`http(s)\` image sources; local paths and data URLs need no flag. \`markdown\` backs the \`Markdown\` component in \`@vuedraw/components\`. Changing them requires restarting \`npm run dev\` so the Go host can be rebuilt. The application is a Go module: \`main.go\` opens the window and \`commands.go\` registers an \`app.echo\` example command. \`npm run dev\` and \`npm run build\` compile this module with your commands. Restart \`npm run dev\` after changing Go code.\n`,
    'package.json': `${JSON.stringify({
      name: packageName,
      version: '0.0.0',
      private: true,
      type: 'module',
      scripts: {
        dev: 'vuedraw dev',
        build: 'vuedraw build',
        release: 'vuedraw release',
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
    'vuedraw.config.json': `${JSON.stringify({
      window: { title: packageName, width: 800, height: 600, minWidth: 480, minHeight: 360, resizable: true },
      native: { features: [] },
      moejs: { jit: false },
      release: { name: packageName, identifier: `dev.vuedraw.${packageName}` },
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
import { vuedrawStyles, vuedrawWindowConfig } from '@vuedraw/cli/config'

const appPath = (path: string) => fileURLToPath(new URL(path, import.meta.url))

export default defineConfig(({ mode }) => ({
  plugins: [vuedrawWindowConfig(), vuedrawStyles(), vue()],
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
    'go.mod': `module ${packageName}\n\ngo 1.26.0\n\nrequire github.com/r1cardohj/vuedraw v${version}\n`,
    'main.go': `package main\n\nimport (\n  "flag"\n  "log"\n\n  "github.com/r1cardohj/vuedraw"\n)\n\nvar applicationBundle vuedraw.Bundle\n\nfunc main() {\n  bundlePath := flag.String("app", "", "path to an external application bundle")\n  watch := flag.Bool("reload", false, "reload the application when the bundle changes")\n  flag.Parse()\n  options := vuedraw.Options{Bundle: applicationBundle}\n  if *bundlePath != "" {\n    options.Bundle = vuedraw.BundleFile(*bundlePath)\n    options.Watch = *watch\n  }\n  app, err := vuedraw.NewApp(options)\n  if err != nil {\n    log.Fatal(err)\n  }\n  if err := app.Run(); err != nil {\n    log.Fatal(err)\n  }\n}\n`,
    'commands.go': `package main\n\nimport (\n  "context"\n  "encoding/json"\n\n  "github.com/r1cardohj/vuedraw/native"\n)\n\ntype echoRequest struct {\n  Message string \`json:"message"\`\n}\n\nfunc init() {\n  native.Register("app.echo", func(ctx context.Context, payload json.RawMessage) (json.RawMessage, error) {\n    var request echoRequest\n    if err := json.Unmarshal(payload, &request); err != nil {\n      return nil, err\n    }\n    return json.Marshal(map[string]string{"message": request.Message})\n  })\n}\n`,
    'src/components.d.ts': `import type { Button, Input, ScrollView, Text, View, VirtualList } from '@vuedraw/components'

declare module 'vue' {
  export interface GlobalComponents {
    View: typeof View
    Text: typeof Text
    Button: typeof Button
    Input: typeof Input
    ScrollView: typeof ScrollView
    VirtualList: typeof VirtualList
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
