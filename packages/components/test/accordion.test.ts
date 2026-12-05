import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { describe, expect, it } from 'vitest'
import { createApp } from '@vuedraw/core'
import { TestHost } from '../../core/test/helpers'
import { Accordion, AccordionItem } from '../src/accordion'
import type { NativeNode } from '@vuedraw/renderer-interface'

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

function mountAccordion() {
  const host = new TestHost()
  const app = createApp(defineComponent({
    setup() {
      return () => h(Accordion, {}, () => [
        h(AccordionItem, { itemKey: 'one' }, {
          header: () => h('text', 'One'),
          default: () => h('view', { style: { height: 40 } }),
        }),
        h(AccordionItem, { itemKey: 'two' }, {
          header: () => h('text', 'Two'),
          default: () => h('view', { style: { height: 40 } }),
        }),
      ])
    },
  }), host)
  app.mount()
  return host
}

function items(host: TestHost): NativeNode[] {
  return host.frames.at(-1)!.roots[0]!.children
}

function headerOf(item: NativeNode): NativeNode {
  return item.children[0]!
}

function collapseOf(item: NativeNode): NativeNode {
  return item.children[1]!
}

describe('Accordion', () => {
  it('starts closed and opens one section at a time', async () => {
    const host = mountAccordion()
    expect(collapseOf(items(host)[0]!).style.height).toBe(0)
    expect(collapseOf(items(host)[1]!).style.height).toBe(0)

    host.clickElement(headerOf(items(host)[0]!).id)
    await flushRender()
    expect(collapseOf(items(host)[0]!).style.height).not.toBe(0)
    expect(collapseOf(items(host)[1]!).style.height).toBe(0)

    host.clickElement(headerOf(items(host)[1]!).id)
    await flushRender()
    expect(collapseOf(items(host)[0]!).style.height).toBe(0)
    expect(collapseOf(items(host)[1]!).style.height).not.toBe(0)

    host.clickElement(headerOf(items(host)[1]!).id)
    await flushRender()
    expect(collapseOf(items(host)[0]!).style.height).toBe(0)
    expect(collapseOf(items(host)[1]!).style.height).toBe(0)
  })
})