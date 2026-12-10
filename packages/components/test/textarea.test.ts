import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { describe, expect, it } from 'vitest'
import { createApp, ref } from '@vuedraw/core'
import { findNativeType, nativeText, TestHost } from '../../core/test/helpers'
import { TextArea, type TextAreaExpose } from '../src/textarea'

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

function mountArea(initial = '', tabSize?: number) {
  const host = new TestHost()
  const value = ref(initial)
  const areaRef = ref<TextAreaExpose | null>(null)
  const app = createApp(defineComponent({
    setup() {
      return () => h('view', { style: { width: 300, height: 200 } }, [
        h(TextArea, {
          ref: areaRef,
          modelValue: value.value,
          'onUpdate:modelValue': (next: string) => { value.value = next },
          placeholder: 'Write markdown',
          ...(tabSize !== undefined ? { tabSize } : {}),
          style: { width: 280 },
        }),
      ])
    },
  }), host)
  app.mount()
  return { host, value, areaRef }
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

  it('exposes imperative focus for toolbar commands', async () => {
    const { host, areaRef } = mountArea('hello')
    await flushRender()
    areaRef.value?.focus()
    await flushRender()
    const area = findNativeType(host.frames.at(-1), 'textarea')!
    expect(host.frames.at(-1)?.focusedId).toBe(area.id)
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

  it('exposes get/set selection and cursor offsets', async () => {
    const { host, areaRef } = mountArea('hello world')
    await focus(host)
    const area = areaRef.value!
    expect(area.getSelection()).toEqual({ start: 11, end: 11 })

    area.setSelection(0, 5)
    await flushRender()
    const selected = findNativeType(host.frames.at(-1), 'textarea')!
    expect(selected.selectionStart).toBe(0)
    expect(selected.selectionEnd).toBe(5)
    expect(area.getSelection()).toEqual({ start: 0, end: 5 })

    area.setCursor(6)
    await flushRender()
    const collapsed = findNativeType(host.frames.at(-1), 'textarea')!
    expect(collapsed.cursor).toBe(6)
    expect(collapsed.selectionStart).toBe(6)
    expect(collapsed.selectionEnd).toBe(6)
    expect(area.getSelection()).toEqual({ start: 6, end: 6 })

    area.setSelection(100, -3)
    await flushRender()
    expect(area.getSelection()).toEqual({ start: 0, end: 11 })
  })

  it('setValueAndSelection wraps a range without jumping the caret to the end', async () => {
    const { host, value, areaRef } = mountArea('say hello')
    await focus(host)
    const area = areaRef.value!
    area.setSelection(4, 9)
    await flushRender()

    const { start, end } = area.getSelection()
    const wrapped = `${value.value.slice(0, start)}**${value.value.slice(start, end)}**${value.value.slice(end)}`
    area.setValueAndSelection(wrapped, start, start + (end - start) + 4)
    await flushRender()

    expect(value.value).toBe('say **hello**')
    const native = findNativeType(host.frames.at(-1), 'textarea')!
    expect(native.selectionStart).toBe(4)
    expect(native.selectionEnd).toBe(13)
    expect(area.getSelection()).toEqual({ start: 4, end: 13 })

    host.keyDown('z', { ctrlKey: true })
    await flushRender()
    expect(value.value).toBe('say hello')
    expect(area.getSelection()).toEqual({ start: 4, end: 9 })
  })

  it('parent modelValue patch preserves caret and keeps undo history', async () => {
    const { host, value, areaRef } = mountArea('hello')
    await focus(host)
    const area = areaRef.value!

    host.keyDown('Home', { ctrlKey: true })
    host.keyDown('End')
    host.textInput('!')
    await flushRender()
    expect(value.value).toBe('hello!')
    area.setCursor(3)
    await flushRender()
    expect(area.getSelection()).toEqual({ start: 3, end: 3 })

    // Parent transform via v-model (wrap) — soft patch, not replaceDocument.
    value.value = '**hello!**'
    await flushRender()
    expect(value.value).toBe('**hello!**')
    expect(area.getSelection()).toEqual({ start: 3, end: 3 })

    host.keyDown('z', { ctrlKey: true })
    await flushRender()
    expect(value.value).toBe('hello!')
    expect(area.getSelection()).toEqual({ start: 3, end: 3 })

    host.keyDown('z', { ctrlKey: true })
    await flushRender()
    expect(value.value).toBe('hello')
  })

  it('parent modelValue patch clamps selection when the document shrinks', async () => {
    const { host, value, areaRef } = mountArea('abcdef')
    await focus(host)
    const area = areaRef.value!
    area.setSelection(2, 5)
    await flushRender()

    value.value = 'ab'
    await flushRender()
    expect(area.getSelection()).toEqual({ start: 2, end: 2 })
  })

  it('replaceDocument clears undo and places the caret for open/reload', async () => {
    const { host, value, areaRef } = mountArea('draft')
    await focus(host)
    const area = areaRef.value!

    host.textInput('!')
    await flushRender()
    expect(value.value).toBe('draft!')

    area.replaceDocument('# opened file')
    await flushRender()
    expect(value.value).toBe('# opened file')
    expect(area.getSelection()).toEqual({ start: 0, end: 0 })

    host.keyDown('z', { ctrlKey: true })
    await flushRender()
    expect(value.value).toBe('# opened file')

    area.replaceDocument('restored', 3, 8)
    await flushRender()
    expect(value.value).toBe('restored')
    expect(area.getSelection()).toEqual({ start: 3, end: 8 })
  })

  it('Tab inserts a soft tab at the caret and keeps focus', async () => {
    const { host, value, areaRef } = mountArea('ab')
    const id = await focus(host)
    const area = areaRef.value!
    area.setCursor(1)
    await flushRender()

    host.keyDown('Tab')
    await flushRender()
    expect(value.value).toBe('a  b')
    expect(area.getSelection()).toEqual({ start: 3, end: 3 })
    expect(host.frames.at(-1)?.focusedId).toBe(id)
  })

  it('Tab indents every line touched by a selection', async () => {
    const { host, value, areaRef } = mountArea('- one\n- two\n- three')
    await focus(host)
    const area = areaRef.value!
    area.setSelection(0, 11) // through "- two"
    await flushRender()

    host.keyDown('Tab')
    await flushRender()
    expect(value.value).toBe('  - one\n  - two\n- three')
    expect(area.getSelection()).toEqual({ start: 2, end: 15 })
  })

  it('Shift-Tab unindents the current line or selected lines', async () => {
    const { host, value, areaRef } = mountArea('    nested\n  item')
    await focus(host)
    const area = areaRef.value!

    area.setCursor(4)
    await flushRender()
    host.keyDown('Tab', { shiftKey: true })
    await flushRender()
    expect(value.value).toBe('  nested\n  item')
    expect(area.getSelection()).toEqual({ start: 2, end: 2 })

    area.setSelection(0, value.value.length)
    await flushRender()
    host.keyDown('Tab', { shiftKey: true })
    await flushRender()
    expect(value.value).toBe('nested\nitem')
  })

  it('tabSize configures soft-tab width', async () => {
    const { host, value, areaRef } = mountArea('x', 4)
    await focus(host)
    const area = areaRef.value!
    area.setCursor(0)
    await flushRender()

    host.keyDown('Tab')
    await flushRender()
    expect(value.value).toBe('    x')
    expect(area.getSelection()).toEqual({ start: 4, end: 4 })

    host.keyDown('Tab', { shiftKey: true })
    await flushRender()
    expect(value.value).toBe('x')
  })

  it('Tab indent is undoable', async () => {
    const { host, value, areaRef } = mountArea('a\nb')
    await focus(host)
    const area = areaRef.value!
    area.setSelection(0, 3)
    await flushRender()

    host.keyDown('Tab')
    await flushRender()
    expect(value.value).toBe('  a\n  b')

    host.keyDown('z', { ctrlKey: true })
    await flushRender()
    expect(value.value).toBe('a\nb')
  })
})
