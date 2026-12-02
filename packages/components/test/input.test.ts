import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { describe, expect, it, vi } from 'vitest'
import { createApp, ref } from '@vuedraw/core'
import { findNativeText, nativeText, TestHost } from '../../core/test/helpers'
import { Input } from '../src/input'

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

describe('Input', () => {
  it('edits controlled text with keyboard navigation and focus', async () => {
    const host = new TestHost()
    const value = ref('')
    const enter = vi.fn()
    const app = createApp(defineComponent({
      setup() {
        return () => h('view', { style: { width: 300, height: 200 } }, [
          h(Input, {
            modelValue: value.value,
            'onUpdate:modelValue': (nextValue: string) => { value.value = nextValue },
            placeholder: 'Task',
            style: { width: 200 },
            onEnter: enter,
          }),
        ])
      },
    }), host)
    app.mount()

    expect(nativeText(host.frames.at(-1))).toEqual(['Task'])
    const input = findNativeText(host.frames.at(-1), 'Task')
    expect(input).toBeDefined()

    host.clickElement(input!.id)
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(input!.id)

    host.textInput('A')
    host.textInput('😀')
    await flushRender()
    expect(value.value).toBe('A😀')

    host.keyDown('ArrowLeft')
    host.keyDown('Backspace')
    await flushRender()
    expect(value.value).toBe('😀')

    host.keyDown('Delete')
    await flushRender()
    expect(value.value).toBe('')

    value.value = 'Reset'
    await flushRender()
    host.keyDown('Backspace')
    await flushRender()
    expect(value.value).toBe('Rese')

    host.keyDown('Enter')
    expect(enter).toHaveBeenCalledWith('Rese')

    host.click(250, 100)
    host.textInput('ignored')
    await flushRender()
    expect(value.value).toBe('Rese')

    app.unmount()
  })
})
