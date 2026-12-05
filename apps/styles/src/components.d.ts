import type { Button, CheckBox, Collapse, Input, Markdown, ScrollView, Text, View, VirtualList, VTransition } from '@vuedraw/components'

declare module 'vue' {
  export interface GlobalComponents {
    View: typeof View
    Text: typeof Text
    Button: typeof Button
    CheckBox: typeof CheckBox
    Collapse: typeof Collapse
    Input: typeof Input
    Markdown: typeof Markdown
    ScrollView: typeof ScrollView
    VTransition: typeof VTransition
    VirtualList: typeof VirtualList
  }
}

export {}