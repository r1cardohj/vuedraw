import type { Component } from '@vue/runtime-core'
import ButtonDemo from './ButtonDemo.vue'
import TextDemo from './TextDemo.vue'
import CanvasDemo from './CanvasDemo.vue'
import CheckBoxDemo from './CheckBoxDemo.vue'
import SwitchDemo from './SwitchDemo.vue'
import SliderDemo from './SliderDemo.vue'
import ProgressDemo from './ProgressDemo.vue'
import SelectDemo from './SelectDemo.vue'
import TooltipDemo from './TooltipDemo.vue'
import PopperDemo from './PopperDemo.vue'
import ToastDemo from './ToastDemo.vue'
import DialogDemo from './DialogDemo.vue'
import CollapseDemo from './CollapseDemo.vue'
import AccordionDemo from './AccordionDemo.vue'
import ScrollViewDemo from './ScrollViewDemo.vue'
import VirtualListDemo from './VirtualListDemo.vue'
import TransitionDemo from './TransitionDemo.vue'
import TransitionGroupDemo from './TransitionGroupDemo.vue'

export const demos: Record<string, Component> = {
  button: ButtonDemo,
  text: TextDemo,
  canvas: CanvasDemo,
  checkbox: CheckBoxDemo,
  switch: SwitchDemo,
  slider: SliderDemo,
  progress: ProgressDemo,
  select: SelectDemo,
  tooltip: TooltipDemo,
  popper: PopperDemo,
  toast: ToastDemo,
  dialog: DialogDemo,
  collapse: CollapseDemo,
  accordion: AccordionDemo,
  scrollview: ScrollViewDemo,
  virtuallist: VirtualListDemo,
  transition: TransitionDemo,
  transitiongroup: TransitionGroupDemo,
}
