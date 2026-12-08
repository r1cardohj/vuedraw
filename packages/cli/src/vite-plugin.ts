import { readFileSync, realpathSync } from 'node:fs'
import { readdir } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { parse, type SFCBlock, type SFCDescriptor } from '@vue/compiler-sfc'
import postcss from 'postcss'
import { build as viteBuild, type Plugin } from 'vite'

const supportedProperties = new Set([
  'width',
  'height',
  'minWidth',
  'maxWidth',
  'minHeight',
  'maxHeight',
  'padding',
  'paddingTop',
  'paddingRight',
  'paddingBottom',
  'paddingLeft',
  'margin',
  'marginTop',
  'marginRight',
  'marginBottom',
  'marginLeft',
  'gap',
  'flexGrow',
  'flexShrink',
  'flexDirection',
  'alignItems',
  'justifyContent',
  'position',
  'inset',
  'top',
  'right',
  'bottom',
  'left',
  'zIndex',
  'opacity',
  'transform',
  'transition',
  'scrollBehavior',
  'overflowY',
  'backgroundColor',
  'borderRadius',
  'borderWidth',
  'borderColor',
  'color',
  'fontSize',
  'fontWeight',
])

function toCamelCase(property: string): string {
  return property.replace(/-([a-z])/g, (_, letter: string) => letter.toUpperCase())
}

function parseValue(value: string): number | string {
  if (/^-?\d+(\.\d+)?(px)?$/.test(value)) return Number.parseFloat(value)
  return value
}

function compileStyles(css: string, filename: string): Record<string, Record<string, number | string>> {
  const styles: Record<string, Record<string, number | string>> = {}
  const root = postcss.parse(css, { from: filename })

  root.walkRules((rule) => {
    const match = /^\.([a-zA-Z_-][\w-]*)$/.exec(rule.selector.trim())
    if (!match) {
      console.warn(`[vuedraw] Unsupported selector "${rule.selector}" in ${filename}`)
      return
    }
    const className = match[1]
    if (!className) return
    const style: Record<string, number | string> = {}
    rule.walkDecls((declaration) => {
      const property = toCamelCase(declaration.prop)
      if (!supportedProperties.has(property)) {
        console.warn(`[vuedraw] Unsupported property "${declaration.prop}" in ${filename}`)
        return
      }
      style[property] = parseValue(declaration.value)
    })
    styles[className] = { ...styles[className], ...style }
  })

  return styles
}

const virtualPrefix = '\0vuedraw-style:'

function compileVirtualStyle(id: string): string {
  const separator = id.lastIndexOf(':')
  const filename = decodeURIComponent(id.slice(virtualPrefix.length, separator))
  const index = Number(id.slice(separator + 1))
  const source = readFileSync(filename, 'utf-8')
  const { descriptor } = parse(source, { filename })
  const block = descriptor.styles[index]
  if (!block) throw new Error(`Missing style block ${index} in ${filename}`)
  if (block.scoped) {
    console.warn(`[vuedraw] Scoped styles are not supported yet in ${filename}`)
  }
  const styles = compileStyles(block.content, filename)
  const registrationId = `${filename}:style:${index}`

  return [
    `import { registerStyles } from '@vuedraw/core';`,
    `globalThis.__vuedrawHmr?.registerStyle(${JSON.stringify(registrationId)});`,
    `registerStyles(${JSON.stringify(registrationId)}, ${JSON.stringify(styles)});`,
    'export default {};',
  ].join('\n')
}

const developmentHeaderPrefix = '//# vuedraw-hmr '
const hmrRuntimeId = 'virtual:vuedraw-hmr'
const resolvedHmrRuntimeId = '\0vuedraw-hmr'
const vendorGlobal = '__vuedrawDevVendor'
const vendorName = 'VuedrawDevVendor'

const developmentExternals = ['vue', '@vue/runtime-core', '@vue/reactivity', '@vuedraw/core']
const developmentGlobals: Record<string, string> = {
  vue: `globalThis.${vendorGlobal}.runtimeCore`,
  '@vue/runtime-core': `globalThis.${vendorGlobal}.runtimeCore`,
  '@vue/reactivity': `globalThis.${vendorGlobal}.reactivity`,
  '@vuedraw/core': `globalThis.${vendorGlobal}.core`,
}

function normalizeModuleId(id: string): string {
  return id.replace(/\\/g, '/').split('?')[0] ?? id
}

// Vite resolves module ids through the filesystem, so a root that passes
// through a symlink (macOS /var, linked workspaces) reaches transform as the
// real path and would never match a plain path.resolve.
function realModuleId(file: string): string {
  try {
    return normalizeModuleId(realpathSync(file))
  } catch {
    return normalizeModuleId(file)
  }
}

function equalBlock(left: SFCBlock | null, right: SFCBlock | null): boolean {
  if (!left || !right) return left === right
  return left.content === right.content
    && Object.keys(left.attrs).length === Object.keys(right.attrs).length
    && Object.entries(left.attrs).every(([key, value]) => right.attrs[key] === value)
}

function canRerender(previous: SFCDescriptor, next: SFCDescriptor): boolean {
  return equalBlock(previous.script, next.script)
    && equalBlock(previous.scriptSetup, next.scriptSetup)
    && previous.customBlocks.length === next.customBlocks.length
    && previous.customBlocks.every((block, index) => equalBlock(block, next.customBlocks[index] ?? null))
}

function isStyleOnlyChange(previous: SFCDescriptor, next: SFCDescriptor): boolean {
  return canRerender(previous, next) && equalBlock(previous.template, next.template)
}

async function buildDevelopmentVendor(): Promise<string> {
  const result = await viteBuild({
    configFile: false,
    mode: 'development',
    logLevel: 'silent',
    define: {
      'process.env.NODE_ENV': JSON.stringify('development'),
      __VUE_OPTIONS_API__: 'true',
      __VUE_PROD_DEVTOOLS__: 'true',
      __VUE_PROD_HYDRATION_MISMATCH_DETAILS__: 'false',
    },
    resolve: {
      alias: {
        vue: '@vue/runtime-core',
      },
      dedupe: ['@vue/runtime-core', '@vue/reactivity'],
    },
    build: {
      target: 'es2020',
      write: false,
      emptyOutDir: false,
      minify: false,
      lib: {
        entry: fileURLToPath(new URL(/* @vite-ignore */ './dev-vendor.js', import.meta.url)),
        name: vendorName,
        formats: ['iife'],
      },
    },
  })
  const output = Array.isArray(result) ? result[0] : result
  if (!output || !('output' in output)) throw new Error('Development vendor build returned no output')
  const chunk = output.output.find((item) => item.type === 'chunk' && item.isEntry)
  if (!chunk || chunk.type !== 'chunk') throw new Error('Development vendor entry is missing')
  return chunk.code
}

export function vuedrawHmr(): Plugin {
  const coreSourceDirectory = fileURLToPath(new URL(/* @vite-ignore */ '../../core/src/', import.meta.url))
  let initialBuild = true
  let entryFile = ''
  let vendorSource = ''
  let fullReload = false
  const changedComponents = new Set<string>()
  const descriptors = new Map<string, SFCDescriptor>()
  const pendingDescriptors = new Map<string, SFCDescriptor>()

  return {
    name: 'vuedraw-hmr',
    enforce: 'post',
    config() {
      return {
        define: {
          __VUE_PROD_DEVTOOLS__: 'true',
        },
        build: {
          minify: false,
          rollupOptions: {
            external: developmentExternals,
            output: {
              globals: developmentGlobals,
            },
          },
        },
      }
    },
    configResolved(config) {
      entryFile = realModuleId(path.resolve(config.root, 'src/main.ts'))
    },
    watchChange(id) {
      if (initialBuild) return
      const file = normalizeModuleId(id)
      if (!file.endsWith('.vue')) fullReload = true
      else changedComponents.add(file)
    },
    async buildStart() {
      pendingDescriptors.clear()
      vendorSource = await buildDevelopmentVendor()
      try {
        const files = await readdir(coreSourceDirectory, { recursive: true })
        for (const file of files) {
          if (file.endsWith('.ts')) this.addWatchFile(path.join(coreSourceDirectory, file))
        }
      } catch (error) {
        if ((error as NodeJS.ErrnoException).code !== 'ENOENT') throw error
      }
    },
    resolveId(id) {
      return id === hmrRuntimeId ? resolvedHmrRuntimeId : null
    },
    load(id) {
      if (id !== resolvedHmrRuntimeId) return null
      return `import { installHmrRuntime } from '@vuedraw/core';\ninstallHmrRuntime();`
    },
    transform(code, id) {
      const file = normalizeModuleId(id)
      if (!id.includes('?') && file === entryFile) {
        return { code: `import ${JSON.stringify(hmrRuntimeId)};\n${code}`, map: null }
      }
      if (id.includes('?') || !file.endsWith('.vue')) return null

      const descriptor = parse(readFileSync(file, 'utf-8'), { filename: file }).descriptor
      const previous = descriptors.get(file)
      const changed = changedComponents.has(file)
      const update = !changed
        ? 'none'
        : previous === undefined
          ? 'reload'
          : isStyleOnlyChange(previous, descriptor)
            ? 'style'
            : canRerender(previous, descriptor) ? 'rerender' : 'reload'
      pendingDescriptors.set(file, descriptor)
      const hmrId = JSON.stringify(file)
      return {
        code: `${code}\n_sfc_main.__hmrId = ${hmrId};\nglobalThis.__vuedrawHmr.register(${hmrId}, _sfc_main, ${JSON.stringify(update)});`,
        map: null,
      }
    },
    generateBundle(_options, bundle) {
      for (const output of Object.values(bundle)) {
        if (output.type !== 'chunk' || !output.isEntry) continue
        const manifest = JSON.stringify({ fullReload })
        const vendor = `globalThis.${vendorGlobal} ??= (() => {\n${vendorSource}\nreturn ${vendorName};\n})();`
        output.code = `${developmentHeaderPrefix}${manifest}\n${vendor}\n${output.code}`
      }
      for (const [file, descriptor] of pendingDescriptors) descriptors.set(file, descriptor)
      initialBuild = false
      fullReload = false
      changedComponents.clear()
    },
  }
}

export function vuedrawStyles(): Plugin {
  return {
    name: 'vuedraw-styles',
    enforce: 'post',
    resolveId(id) {
      return id.startsWith(virtualPrefix) ? id : null
    },
    load(id) {
      return id.startsWith(virtualPrefix) ? compileVirtualStyle(id) : null
    },
    transform(code, id) {
      if (!id.endsWith('.vue')) return null
      let transformed = false
      const result = code.replace(
        /import\s+["'][^"']+\.vue\?vue&type=style[^"']+["'];?/g,
        (statement) => {
          const queryString = statement.split('?')[1]
          const index = new URLSearchParams(queryString).get('index') ?? '0'
          transformed = true
          return `import ${JSON.stringify(`${virtualPrefix}${encodeURIComponent(id)}:${index}`)};`
        },
      )
      return transformed ? result : null
    },
  }
}
