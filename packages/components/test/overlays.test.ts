import { defineComponent, h, nextTick } from '@vue/runtime-core'
import { describe, expect, it } from 'vitest'
import { createApp, ref } from '@vuedraw/core'
import { TestHost } from '../../core/test/helpers'
import { Dialog } from '../src/dialog'
import { ToastHost } from '../src/toast'
import { dismissToast, removeToast, showToast, toastItems } from '../src/overlays'

async function flushRender(): Promise<void> {
  await nextTick()
  await new Promise<void>((resolve) => { setTimeout(resolve, 0) })
}

describe('toast registry', () => {
  it('pushes, marks leaving and removes', () => {
    toastItems.splice(0, toastItems.length)
    const id = showToast('hello', { duration: 0 })
    expect(toastItems).toHaveLength(1)
    expect(toastItems[0]!.leaving).toBe(false)
    dismissToast(id)
    expect(toastItems[0]!.leaving).toBe(true)
    removeToast(id)
    expect(toastItems).toHaveLength(0)
  })

  it('re-shows the same message instead of stacking', () => {
    toastItems.splice(0, toastItems.length)
    const a = showToast('same', { duration: 0 })
    const b = showToast('same', { duration: 0 })
    expect(a).toBe(b)
    expect(toastItems).toHaveLength(1)
    toastItems.splice(0, toastItems.length)
  })

  it('caps showing toasts and exits the oldest', () => {
    toastItems.splice(0, toastItems.length)
    for (const message of ['one', 'two', 'three', 'four']) showToast(message, { duration: 0 })
    expect(toastItems).toHaveLength(4)
    expect(toastItems[0]!.leaving).toBe(true)
    expect(toastItems.slice(1).every((entry) => !entry.leaving)).toBe(true)
    toastItems.splice(0, toastItems.length)
  })
})

describe('ToastHost', () => {
  it('renders a glass capsule per toast', async () => {
    toastItems.splice(0, toastItems.length)
    showToast('saved', { kind: 'success', duration: 0 })
    const host = new TestHost()
    const app = createApp(defineComponent({ setup: () => () => h(ToastHost) }), host)
    app.mount()
    await flushRender()
    const stack = host.frames.at(-1)!.roots[0]!
    expect(stack.children).toHaveLength(1)
    const capsule = stack.children[0]!.children[0]!
    expect(capsule.style.backgroundColor).toBe('#FFFFFFD9')
    expect(stack.style.zIndex).toBe(100)
    removeToast(toastItems[0]!.id)
    await flushRender()
    expect(host.frames.at(-1)!.roots[0]!.children).toHaveLength(0)
  })
})

describe('Dialog', () => {
  it('renders scrim and card, confirm closes', async () => {
    const host = new TestHost()
    const open = ref(true)
    let confirmed = 0
    const app = createApp(defineComponent({
      setup() {
        return () => h(Dialog, {
          modelValue: open.value,
          'onUpdate:modelValue': (v: boolean) => { open.value = v },
          title: 'Delete?',
          message: 'Cannot undo.',
          onConfirm: () => { confirmed++ },
        })
      },
    }), host)
    app.mount()
    await flushRender()
    const root = host.frames.at(-1)!.roots[0]!
    const scrim = root.children[0]!
    const center = root.children[1]!
    const card = center.children[0]!
    expect(scrim.style.backgroundColor).toBe('#00000040')
    expect(card.style.backgroundColor).toBe('#F5F5F7')
    expect(card.style.transform).toBe('translateY(0px)')
    const message = card.children[1]!
    expect(message.style.color).toBe('#6E6E73')
    expect(card.accessibility).toMatchObject({
      role: 'dialog', label: 'Delete?', description: 'Cannot undo.',
    })
    const buttons = card.children.at(-1)!
    const cancel = buttons.children[0]!
    const confirm = buttons.children.at(-1)!
    // Flex-centered view chrome + dark Cancel ink (not host button leaf).
    expect(cancel.type).toBe('view')
    expect(cancel.style).toMatchObject({
      backgroundColor: '#78788033',
      alignItems: 'center',
      justifyContent: 'center',
    })
    expect(cancel.accessibility).toMatchObject({ role: 'button', label: 'Cancel', focusable: true })
    expect(cancel.children[0]?.style.color).toBe('#1D1D1F')
    expect(confirm.style.backgroundColor).toBe('#0A84FF')
    expect(confirm.children[0]?.style.color).toBe('#FFFFFF')
    expect(host.frames.at(-1)?.focusedId).toBe(cancel.id)

    host.keyDown('Tab')
    await flushRender()
    expect(host.frames.at(-1)?.focusedId).toBe(confirm.id)
    host.keyDown('Enter')
    await flushRender()
    expect(confirmed).toBe(1)
    expect(open.value).toBe(false)
  })

  it('dismisses with Escape', async () => {
    const host = new TestHost()
    const open = ref(true)
    let cancelled = 0
    const app = createApp(defineComponent({
      setup() {
        return () => h(Dialog, {
          modelValue: open.value,
          'onUpdate:modelValue': (value: boolean) => { open.value = value },
          title: 'Close?',
          onCancel: () => { cancelled++ },
        })
      },
    }), host)
    app.mount()
    await flushRender()

    host.keyDown('Escape')
    await flushRender()
    expect(cancelled).toBe(1)
    expect(open.value).toBe(false)
    app.unmount()
  })
})
