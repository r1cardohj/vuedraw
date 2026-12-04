import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { describe, expect, it } from 'vitest'
import { createApp, ref } from '@vuedraw/core'
import { findNativeType, nativeText, TestHost } from '../../core/test/helpers'
import { TextArea } from '../src/textarea'

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

function mountArea(initial = '') {
  const host = new TestHost()
  const value = ref(initial)
  const app = createApp(defineComponent({
    setup() {
      return () => h('view', { style: { width: 300, height: 200 } }, [
        h(TextArea, {
          modelValue: value.value,
          'onUpdate:modelValue': (next: string) => { value.value = next },
          placeholder: 'Write markdown',
          style: { width: 280 },
        }),
      ])
    },
  }), host)
  app.mount()
  return { host, value }
}

async function focus(host: TestHost): Promise<number> {
  const area = findNativeType(host.frames.at(-1), 'textarea')
  expect(area).toBeDefined()
  host.clickElement(area!.id)
  await flushRender()
  expect(host.frames.at(-1)?.focusedId).toBe(area!.id)
  return area!.id
}

describe('TextArea', () => {
  it('shows placeholder and takes focus', async () => {
    const { host } = mountArea()
    expect(nativeText(host.frames.at(-1))).toEqual(['Write markdown'])
    await focus(host)
  })

  it('inserts newlines with Enter and pastes multiline text', async () => {
    const { host, value } = mountArea()
    await focus(host)
    host.textInput('a')
    host.keyDown('Enter')
    host.textInput('b')
    await flushRender()
    expect(value.value).toBe('a\nb')
    host.textInput('x\ny')
    await flushRender()
    expect(value.value).toBe('a\nbx\ny')
  })

  it('moves vertically between lines and keeps the goal column', async () => {
    const { host, value } = mountArea('long line\nab\nlong line')
    await focus(host)
    host.keyDown('Home', { ctrlKey: true })
    host.keyDown('ArrowRight')
    host.keyDown('ArrowRight')
    host.keyDown('ArrowRight')
    host.keyDown('ArrowRight')
    await flushRender()
    host.keyDown('ArrowDown')
    await flushRender()
    expect(value.value).toBe('long line\nab\nlong line')
    const frame = host.frames.at(-1)!
    const area = findNativeType(frame, 'textarea')!
    expect(area.cursor).toBe(12)
    host.keyDown('ArrowDown')
    await flushRender()
    const down = findNativeType(host.frames.at(-1), 'textarea')!
    expect(down.cursor).toBe(17)
    host.keyDown('ArrowUp')
    await flushRender()
    const up = findNativeType(host.frames.at(-1), 'textarea')!
    expect(up.cursor).toBe(12)
  })

  it('Home and End stay on the line, Ctrl jumps the document', async () => {
    const { host } = mountArea('hello\nworld')
    await focus(host)
    const cursorOf = () => findNativeType(host.frames.at(-1), 'textarea')!.cursor
    host.keyDown('ArrowUp')
    host.keyDown('End')
    await flushRender()
    expect(cursorOf()).toBe(5)
    host.keyDown('Home')
    await flushRender()
    expect(cursorOf()).toBe(0)
    host.keyDown('End', { ctrlKey: true })
    await flushRender()
    expect(cursorOf()).toBe(11)
    host.keyDown('Home', { ctrlKey: true })
    await flushRender()
    expect(cursorOf()).toBe(0)
  })

  it('extends selection with Shift+ArrowDown and deletes across lines', async () => {
    const { host, value } = mountArea('ab\ncd')
    await focus(host)
    host.keyDown('Home', { ctrlKey: true })
    host.keyDown('ArrowDown', { shiftKey: true })
    await flushRender()
    const area = findNativeType(host.frames.at(-1), 'textarea')!
    expect(area.selectionStart).toBe(0)
    expect(area.selectionEnd).toBe(3)
    host.keyDown('Backspace')
    await flushRender()
    expect(value.value).toBe('cd')
  })

  it('Backspace joins lines and undo restores them', async () => {
    const { host, value } = mountArea('a\nb')
    await focus(host)
    host.keyDown('ArrowUp')
    host.keyDown('End')
    host.keyDown('Delete')
    await flushRender()
    expect(value.value).toBe('ab')
    host.keyDown('z', { ctrlKey: true })
    await flushRender()
    expect(value.value).toBe('a\nb')
  })
})
