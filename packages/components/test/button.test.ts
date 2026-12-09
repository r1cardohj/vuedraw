import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { describe, expect, it, vi } from 'vitest'
import { createApp, ref } from '@vuedraw/core'
import { TestHost } from '../../core/test/helpers'
import { Button } from '../src/index'

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

describe('Button', () => {
  it('activates with Enter and Space while focused', async () => {
    const host = new TestHost()
    const click = vi.fn()
    const app = createApp(defineComponent({
      setup() {
        return () => h(Button, { onClick: click }, { default: () => 'Save' })
      },
    }), host)
    app.mount()

    const button = host.frames.at(-1)!.roots[0]!
    expect(button.accessibility).toMatchObject({ role: 'button', focusable: true, tabStop: true })
    host.keyDown('Tab')
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(button.id)

    host.keyDown('Enter')
    host.keyDown(' ')
    expect(click).toHaveBeenCalledTimes(2)
    app.unmount()
  })

  it('routes native accessibility actions through focus and click', async () => {
    const host = new TestHost()
    const click = vi.fn()
    const app = createApp(defineComponent({
      setup() {
        return () => h(Button, { onClick: click }, { default: () => 'Save' })
      },
    }), host)
    app.mount()
    const button = host.frames.at(-1)!.roots[0]!

    host.accessibilityAction(button.id, 'focus')
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(button.id)
    host.accessibilityAction(button.id, 'press')
    expect(click).toHaveBeenCalledTimes(1)
    app.unmount()
  })

  it('does not focus or activate while disabled', async () => {
    const host = new TestHost()
    const click = vi.fn()
    const disabled = ref(false)
    const app = createApp(defineComponent({
      setup() {
        return () => h(Button, { disabled: disabled.value, onClick: click }, { default: () => 'Save' })
      },
    }), host)
    app.mount()

    const button = host.frames.at(-1)!.roots[0]!
    host.keyDown('Tab')
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(button.id)

    disabled.value = true
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(0)
    expect(host.frames.at(-1)?.roots[0]?.accessibility).toMatchObject({ disabled: true, focusable: false })

    host.keyDown('Tab')
    host.keyDown('Enter')
    host.clickElement(button.id)
    expect(host.frames.at(-1)?.focusedId).toBe(0)
    expect(click).not.toHaveBeenCalled()
    app.unmount()
  })
})
