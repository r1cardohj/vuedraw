import { readFileSync } from 'node:fs'
import { parse } from '@vue/compiler-sfc'
import postcss from 'postcss'
import type { Plugin } from 'vite'

const supportedProperties = new Set([
  'width',
  'height',
  'padding',
  'paddingTop',
  'paddingRight',
  'paddingBottom',
  'paddingLeft',
  'gap',
  'flexGrow',
  'flexShrink',
  'flexDirection',
  'alignItems',
  'justifyContent',
  'backgroundColor',
  'borderRadius',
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
    `registerStyles(${JSON.stringify(registrationId)}, ${JSON.stringify(styles)});`,
    'export default {};',
  ].join('\n')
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
