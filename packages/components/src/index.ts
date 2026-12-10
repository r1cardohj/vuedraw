import { defineComponent, h, type Plugin } from '@vue/runtime-core'
import { CheckBox } from './checkbox'
import { Collapse } from './collapse'
import { Accordion, AccordionItem } from './accordion'
import { TransitionGroup } from './transition-group'
import { Switch } from './switch'
import { Progress } from './progress'
import { Slider } from './slider'
import { ToastHost } from './toast'
import { Dialog } from './dialog'
import { Popper, PopperHost } from './popper'
import { Select } from './select'
import { ContextMenu } from './context-menu'
import { Canvas } from './canvas'
import { MenuItem } from './menu-item'
import { Tooltip } from './tooltip'
import { Icon } from './icon'
import { Image } from './image'
import { Toolbar, ToolbarButton, ToolbarSeparator } from './toolbar'
import { Input } from './input'
import { Link } from './link'
import { Markdown } from './markdown'
import { ScrollView } from './scroll-view'
import { TextArea } from './textarea'
import { VTransition } from './transition'
import { VirtualList } from './virtual-list'

export { CheckBox } from './checkbox'
export { Collapse } from './collapse'
export { Accordion, AccordionItem } from './accordion'
export { TransitionGroup } from './transition-group'
export { VTransitionGroup } from './transition-group'
export { Switch } from './switch'
export { Progress } from './progress'
export { Slider } from './slider'
export { ToastHost } from './toast'
export { Dialog } from './dialog'
export { Popper, PopperHost, useAnchor, computePosition, containsRect } from './popper'
export type { Rect, Size, Side, Alignment, Placement, PositionOptions, PositionResult } from './popper'
export { Select, type SelectOption } from './select'
export { ContextMenu, type ContextMenuItem } from './context-menu'
export { Canvas, CanvasContext2D, type CanvasFillRule, type CanvasLineCap, type CanvasLineJoin, type CanvasSegment } from './canvas'
export { MenuItem } from './menu-item'
export { Tooltip } from './tooltip'
export { showToast, dismissToast, type ToastKind, type ToastOptions } from './overlays'
export { glass } from './glass'
export { Icon, parseSvg, mustParseSvg, type IconName, type SvgIcon } from './icon'
export { Image } from './image'
export { Input } from './input'
export { Link, openURL, safeToOpen } from './link'
export { Markdown, MARKDOWN_DEFAULT_DEBOUNCE_MS, MARKDOWN_WINDOW_THRESHOLD } from './markdown'
export type { MdNode } from './markdown'
export { ScrollView } from './scroll-view'
export { TextArea, type TextAreaExpose, type TextAreaSelection } from './textarea'
export { Toolbar, ToolbarButton, ToolbarSeparator, type ToolbarSize, type ToolbarDirection } from './toolbar'
export { VTransition } from './transition'
export { VirtualList, rowOffsets, rowIndexAt, visibleRowRange, windowFromLayout } from './virtual-list'

export const View = defineComponent({
  name: 'View',
  inheritAttrs: false,
  setup(_, { attrs, slots }) {
    return () => h('view', attrs, slots.default?.())
  },
})

export const Text = defineComponent({
  name: 'Text',
  inheritAttrs: false,
  setup(_, { attrs, slots }) {
    return () => h('text', attrs, slots.default?.())
  },
})

export const Button = defineComponent({
  name: 'Button',
  inheritAttrs: false,
  emits: ['click'],
  setup(_, { attrs, emit, slots }) {
    const disabled = () => attrs.disabled === true || attrs.disabled === ''
    const click = (event: unknown) => {
      if (!disabled()) emit('click', event)
    }
    const keyDown = (event: { key: string }) => {
      if (event.key === 'Enter' || event.key === ' ' || event.key === 'Spacebar') click(event)
    }
    return () => h('button', {
      ...attrs,
      onClick: click,
      onKeydown: [attrs.onKeydown, keyDown],
    }, slots.default?.())
  },
})

export const VuedrawComponents: Plugin = {
  install(app) {
    app.component('View', View)
    app.component('Text', Text)
    app.component('Button', Button)
    app.component('CheckBox', CheckBox)
    app.component('Collapse', Collapse)
    app.component('Accordion', Accordion)
    app.component('AccordionItem', AccordionItem)
    app.component('TransitionGroup', TransitionGroup)
    app.component('VTransitionGroup', TransitionGroup)
    app.component('Switch', Switch)
    app.component('Progress', Progress)
    app.component('Slider', Slider)
    app.component('ToastHost', ToastHost)
    app.component('Dialog', Dialog)
    app.component('Popper', Popper)
    app.component('PopperHost', PopperHost)
    app.component('Select', Select)
    app.component('ContextMenu', ContextMenu)
    app.component('Canvas', Canvas)
    app.component('MenuItem', MenuItem)
    app.component('Tooltip', Tooltip)
    app.component('Icon', Icon)
    app.component('Image', Image)
    app.component('Input', Input)
    app.component('Link', Link)
    app.component('Markdown', Markdown)
    app.component('ScrollView', ScrollView)
    app.component('TextArea', TextArea)
    app.component('Toolbar', Toolbar)
    app.component('ToolbarButton', ToolbarButton)
    app.component('ToolbarSeparator', ToolbarSeparator)
    app.component('VTransition', VTransition)
    app.component('VirtualList', VirtualList)
  },
}
