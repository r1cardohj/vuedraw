import type { Accordion, AccordionItem, Button, CheckBox, Collapse, Dialog, Input, Markdown, MenuItem, Popper, PopperHost, Progress, ScrollView, Select, Slider, Switch, Text, ToastHost, Tooltip, TransitionGroup, View, VirtualList, VTransition } from '@vuedraw/components'

declare module 'vue' {
  export interface GlobalComponents {
    View: typeof View
    Text: typeof Text
    Button: typeof Button
    CheckBox: typeof CheckBox
    Collapse: typeof Collapse
    Accordion: typeof Accordion
    AccordionItem: typeof AccordionItem
    TransitionGroup: typeof TransitionGroup
    VTransitionGroup: typeof TransitionGroup
    Switch: typeof Switch
    Progress: typeof Progress
    Slider: typeof Slider
    Dialog: typeof Dialog
    MenuItem: typeof MenuItem
    Popper: typeof Popper
    PopperHost: typeof PopperHost
    Select: typeof Select
    Tooltip: typeof Tooltip
    ToastHost: typeof ToastHost
    Input: typeof Input
    Markdown: typeof Markdown
    ScrollView: typeof ScrollView
    VTransition: typeof VTransition
    VirtualList: typeof VirtualList
  }
}

export {}