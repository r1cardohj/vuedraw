import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { describe, expect, it, vi } from 'vitest'
import { createApp, ref } from '@vuedraw/core'
import { findNativeNode, findNativeText, nativeText, TestHost } from '../../core/test/helpers'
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

  it('sets values through native accessibility actions and respects disabled', async () => {
    const host = new TestHost()
    const value = ref('Ada')
    const disabled = ref(false)
    const app = createApp(defineComponent({
      setup() {
        return () => h(Input, {
          modelValue: value.value,
          disabled: disabled.value,
          'onUpdate:modelValue': (nextValue: string) => { value.value = nextValue },
        })
      },
    }), host)
    app.mount()
    const input = findNativeText(host.frames.at(-1), 'Ada')!

    host.accessibilityAction(input.id, 'setValue', 'Grace')
    await flushRender()
    expect(value.value).toBe('Grace')
    expect(host.frames.at(-1)?.focusedId).toBe(input.id)

    disabled.value = true
    await flushRender()
    host.accessibilityAction(input.id, 'setValue', 'Blocked')
    host.accessibilityAction(input.id, 'focus')
    await flushRender()
    expect(value.value).toBe('Grace')
    expect(host.frames.at(-1)?.focusedId).toBe(0)
    app.unmount()
  })

  it('applies native text selections including surrogate pairs', async () => {
    const host = new TestHost()
    const app = createApp(defineComponent({
      setup() {
        return () => h(Input, { modelValue: 'A😀B' })
      },
    }), host)
    app.mount()
    const input = findNativeText(host.frames.at(-1), 'A😀B')!

    host.accessibilityAction(input.id, 'selectText', JSON.stringify({ start: 1, end: 3 }))
    await flushRender()
    expect(findNativeNode(host.frames.at(-1), input.id)).toMatchObject({
      cursor: 3,
      selectionStart: 1,
      selectionEnd: 3,
    })
    expect(host.frames.at(-1)?.focusedId).toBe(input.id)
    app.unmount()
  })

  it('selects all and extends selections with modified navigation keys', async () => {
    const host = new TestHost()
    const value = ref('A😀B')
    const app = createApp(defineComponent({
      setup() {
        return () => h(Input, {
          modelValue: value.value,
          'onUpdate:modelValue': (nextValue: string) => { value.value = nextValue },
        })
      },
    }), host)
    app.mount()

    const input = findNativeText(host.frames.at(-1), 'A😀B')
    host.clickElement(input!.id)
    host.keyDown('a', { ctrlKey: true })
    await flushRender()
    expect(findNativeNode(host.frames.at(-1), input!.id)).toMatchObject({
      cursor: 4,
      selectionStart: 0,
      selectionEnd: 4,
    })

    host.textInput('C')
    await flushRender()
    expect(value.value).toBe('C')
    expect(findNativeNode(host.frames.at(-1), input!.id)).toMatchObject({
      cursor: 1,
      selectionStart: 1,
      selectionEnd: 1,
    })

    value.value = 'A😀B'
    await flushRender()
    host.keyDown('a', { metaKey: true })
    host.keyDown('Backspace')
    await flushRender()
    expect(value.value).toBe('')

    value.value = 'A😀B'
    await flushRender()
    host.keyDown('ArrowLeft', { shiftKey: true })
    host.keyDown('ArrowLeft', { shiftKey: true })
    await flushRender()
    expect(findNativeNode(host.frames.at(-1), input!.id)).toMatchObject({
      cursor: 1,
      selectionStart: 1,
      selectionEnd: 4,
    })

    host.textInput('Z')
    await flushRender()
    expect(value.value).toBe('AZ')

    host.keyDown('Home', { shiftKey: true })
    await flushRender()
    expect(findNativeNode(host.frames.at(-1), input!.id)).toMatchObject({
      cursor: 0,
      selectionStart: 0,
      selectionEnd: 2,
    })
    host.keyDown('ArrowLeft')
    host.keyDown('End', { shiftKey: true })
    host.keyDown('Delete')
    await flushRender()
    expect(value.value).toBe('')

    app.unmount()
  })

  it('selects with pointer drags and double-click word gestures', async () => {
    const host = new TestHost()
    const value = ref('hello brave world')
    const app = createApp(defineComponent({
      setup() {
        return () => h(Input, {
          modelValue: value.value,
          'onUpdate:modelValue': (nextValue: string) => { value.value = nextValue },
        })
      },
    }), host)
    app.mount()

    const input = findNativeText(host.frames.at(-1), 'hello brave world')
    host.pointer('pointerdown', 0, 0, input!.id, { textOffset: 0, clickCount: 1 })
    host.pointer('pointermove', 20, 0, undefined, { textOffset: 11 })
    host.pointer('pointerup', 20, 0, undefined, { textOffset: 11 })
    host.pointer('click', 20, 0, input!.id)
    await flushRender()
    expect(findNativeNode(host.frames.at(-1), input!.id)).toMatchObject({
      cursor: 11,
      selectionStart: 0,
      selectionEnd: 11,
    })

    host.pointer('pointerdown', 20, 0, input!.id, { textOffset: 8, clickCount: 2 })
    await flushRender()
    expect(findNativeNode(host.frames.at(-1), input!.id)).toMatchObject({
      cursor: 11,
      selectionStart: 6,
      selectionEnd: 11,
    })

    host.pointer('pointermove', 40, 0, undefined, { textOffset: 14 })
    await flushRender()
    expect(findNativeNode(host.frames.at(-1), input!.id)).toMatchObject({
      cursor: 17,
      selectionStart: 6,
      selectionEnd: 17,
    })
    host.pointer('pointermove', 5, 0, undefined, { textOffset: 2 })
    host.pointer('pointerup', 5, 0, undefined, { textOffset: 2 })
    await flushRender()
    expect(findNativeNode(host.frames.at(-1), input!.id)).toMatchObject({
      cursor: 0,
      selectionStart: 0,
      selectionEnd: 11,
    })

    host.pointer('pointerdown', 5, 0, input!.id, { textOffset: 2, clickCount: 3 })
    host.pointer('pointerup', 5, 0, input!.id, { textOffset: 2, clickCount: 3 })
    await flushRender()
    expect(findNativeNode(host.frames.at(-1), input!.id)).toMatchObject({
      cursor: 17,
      selectionStart: 0,
      selectionEnd: 17,
    })

    app.unmount()
  })

  it('undoes and redoes typing, deletion, and selection replacement', async () => {
    const host = new TestHost()
    const value = ref('')
    const app = createApp(defineComponent({
      setup() {
        return () => h(Input, {
          modelValue: value.value,
          'onUpdate:modelValue': (nextValue: string) => { value.value = nextValue },
        })
      },
    }), host)
    app.mount()

    const input = findNativeText(host.frames.at(-1), '')
    host.clickElement(input!.id)
    host.textInput('A')
    host.textInput('😀')
    await flushRender()
    expect(value.value).toBe('A😀')

    host.keyDown('z', { ctrlKey: true })
    await flushRender()
    expect(value.value).toBe('')
    host.keyDown('z', { ctrlKey: true, shiftKey: true })
    await flushRender()
    expect(value.value).toBe('A😀')
    expect(findNativeNode(host.frames.at(-1), input!.id)?.cursor).toBe(3)

    host.keyDown('Backspace')
    await flushRender()
    expect(value.value).toBe('A')
    host.keyDown('z', { metaKey: true })
    await flushRender()
    expect(value.value).toBe('A😀')

    host.keyDown('a', { ctrlKey: true })
    host.textInput('C')
    await flushRender()
    expect(value.value).toBe('C')
    host.keyDown('z', { ctrlKey: true })
    await flushRender()
    expect(value.value).toBe('A😀')
    expect(findNativeNode(host.frames.at(-1), input!.id)).toMatchObject({
      cursor: 3,
      selectionStart: 0,
      selectionEnd: 3,
    })

    host.keyDown('y', { ctrlKey: true })
    await flushRender()
    expect(value.value).toBe('C')
    expect(findNativeNode(host.frames.at(-1), input!.id)).toMatchObject({
      cursor: 1,
      selectionStart: 1,
      selectionEnd: 1,
    })

    app.unmount()
  })

  it('navigates and deletes whole grapheme clusters', async () => {
    const host = new TestHost()
    const value = ref('A👨‍👩‍👧B')
    const app = createApp(defineComponent({
      setup() {
        return () => h(Input, {
          modelValue: value.value,
          'onUpdate:modelValue': (nextValue: string) => { value.value = nextValue },
        })
      },
    }), host)
    app.mount()

    const input = findNativeText(host.frames.at(-1), 'A👨‍👩‍👧B')
    host.clickElement(input!.id)
    host.keyDown('End')
    await flushRender()
    expect(findNativeNode(host.frames.at(-1), input!.id)).toMatchObject({ cursor: 10 })

    host.keyDown('ArrowLeft')
    await flushRender()
    expect(findNativeNode(host.frames.at(-1), input!.id)).toMatchObject({ cursor: 9 })

    host.keyDown('ArrowLeft')
    await flushRender()
    expect(findNativeNode(host.frames.at(-1), input!.id)).toMatchObject({ cursor: 1 })

    host.keyDown('Delete')
    await flushRender()
    expect(value.value).toBe('AB')

    host.keyDown('ArrowRight')
    host.keyDown('Backspace')
    await flushRender()
    expect(value.value).toBe('A')

    app.unmount()
  })
})
