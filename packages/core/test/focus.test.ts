import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { ref } from '@vue/reactivity'
import type { HostElement } from '@vuedraw/renderer-interface'
import { describe, expect, it, vi } from 'vitest'
import { createApp } from '../src/renderer'
import { findNativeText, findNativeType, TestHost } from './helpers'

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

describe('keyboard focus', () => {
  it('traverses enabled tab stops in tree order and wraps in both directions', async () => {
    const host = new TestHost()
    const buttonKey = vi.fn()
    const app = createApp(defineComponent({
      setup() {
        return () => h('view', [
          h('button', { onKeydown: buttonKey }, 'First'),
          h('input', { placeholder: 'Second' }),
          h('button', { disabled: true }, 'Disabled'),
          h('textarea', { placeholder: 'Pointer only', tabStop: false }),
        ])
      },
    }), host)
    app.mount()

    const first = findNativeText(host.frames.at(-1), 'First')!.id
    const second = findNativeText(host.frames.at(-1), 'Second')!.id
    host.keyDown('Tab')
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(first)
    expect(host.frames.at(-1)?.focusVisibleId).toBe(first)

    host.keyDown('Tab')
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(second)

    host.keyDown('Tab')
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(first)
    expect(buttonKey).not.toHaveBeenCalled()

    host.keyDown('Tab', { shiftKey: true })
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(second)
    app.unmount()
  })

  it('focuses explicit controls on pointer down and emits focus and blur', async () => {
    const host = new TestHost()
    const events: string[] = []
    const app = createApp(defineComponent({
      setup() {
        return () => h('view', [
          h('view', {
            focusable: true,
            onFocus: () => { events.push('focus:custom') },
            onBlur: () => { events.push('blur:custom') },
          }, [h('text', 'Custom')]),
          h('input', {
            placeholder: 'Name',
            onFocus: () => { events.push('focus:input') },
          }),
        ])
      },
    }), host)
    app.mount()

    const custom = host.frames.at(-1)!.roots[0]!.children[0]!.id
    const input = findNativeText(host.frames.at(-1), 'Name')!.id
    host.pointer('pointerdown', 0, 0, custom)
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(custom)
    expect(host.frames.at(-1)?.focusVisibleId).toBe(0)
    expect(events).toEqual(['focus:custom'])

    host.pointer('pointerdown', 0, 0, input)
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(input)
    expect(events).toEqual(['focus:custom', 'blur:custom', 'focus:input'])
    app.unmount()
  })

  it('contains focus in the active dialog and restores it on close', async () => {
    const host = new TestHost()
    const open = ref(false)
    const app = createApp(defineComponent({
      setup() {
        return () => h('view', [
          h('button', 'Outside'),
          open.value
            ? h('view', {
              focusable: true,
              tabStop: false,
              accessibility: { role: 'dialog', label: 'Confirmation' },
            }, [
              h('button', 'First action'),
              h('button', 'Second action'),
            ])
            : null,
        ])
      },
    }), host)
    app.mount()

    const outside = findNativeText(host.frames.at(-1), 'Outside')!.id
    host.keyDown('Tab')
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(outside)

    open.value = true
    await flushRender()
    const first = findNativeText(host.frames.at(-1), 'First action')!.id
    const second = findNativeText(host.frames.at(-1), 'Second action')!.id
    expect(host.frames.at(-1)?.focusedId).toBe(first)

    host.keyDown('Tab')
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(second)
    host.keyDown('Tab')
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(first)

    host.pointer('pointerdown', 0, 0, outside)
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(first)

    open.value = false
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(outside)
    app.unmount()
  })

  it('focuses an autoFocus element once without stealing later navigation', async () => {
    const host = new TestHost()
    const revision = ref(0)
    const app = createApp(defineComponent({
      setup() {
        return () => h('view', { revision: revision.value }, [
          h('input', { placeholder: 'Automatic', autoFocus: true }),
          h('button', 'Later'),
        ])
      },
    }), host)
    app.mount()
    await flushRender()

    const automatic = findNativeText(host.frames.at(-1), 'Automatic')!.id
    const later = findNativeText(host.frames.at(-1), 'Later')!.id
    expect(host.frames.at(-1)?.focusedId).toBe(automatic)

    host.keyDown('Tab')
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(later)
    revision.value += 1
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(later)
    app.unmount()
  })

  it('supports programmatic focus and blur through host element refs', async () => {
    const host = new TestHost()
    let first: HostElement | null = null
    let second: HostElement | null = null
    const app = createApp(defineComponent({
      setup() {
        return () => h('view', [
          h('button', { ref: (value) => { first = value as unknown as HostElement } }, 'First'),
          h('button', { ref: (value) => { second = value as unknown as HostElement } }, 'Second'),
        ])
      },
    }), host)
    app.mount()
    await flushRender()

    second!.focus!()
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(findNativeText(host.frames.at(-1), 'Second')!.id)

    first!.focus!()
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(findNativeText(host.frames.at(-1), 'First')!.id)

    first!.blur!()
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(0)
    app.unmount()
  })

  it('clears focus when the focused element is removed', async () => {
    const host = new TestHost()
    const shown = ref(true)
    const app = createApp(defineComponent({
      setup() {
        return () => h('view', [
          shown.value ? h('button', 'Temporary') : null,
          h('input', { placeholder: 'Remaining' }),
        ])
      },
    }), host)
    app.mount()

    const temporary = findNativeText(host.frames.at(-1), 'Temporary')!.id
    host.keyDown('Tab')
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(temporary)

    shown.value = false
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(0)
    expect(findNativeType(host.frames.at(-1), 'button')).toBeUndefined()

    host.keyDown('Tab')
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(findNativeText(host.frames.at(-1), 'Remaining')!.id)
    app.unmount()
  })
})
