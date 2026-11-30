import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { describe, expect, it, vi } from 'vitest'
import { createApp, ref } from '@vuedraw/core'
import { TestHost } from '../../core/test/helpers'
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

    expect(host.frames.at(-1)?.commands[1]).toMatchObject({ kind: 'text', text: 'Task', color: '#9ca3af' })

    host.click(10, 10)
    await flushRender()
    expect(host.frames.at(-1)?.commands.some((command) => command.kind === 'rect' && command.width === 1)).toBe(true)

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
