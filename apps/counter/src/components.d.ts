import type { Button, CheckBox, Input, Markdown, ScrollView, Text, View, VirtualList } from '@vuedraw/components'

declare module 'vue' {
  export interface GlobalComponents {
    View: typeof View
    Text: typeof Text
    Button: typeof Button
    CheckBox: typeof CheckBox
    Input: typeof Input
    Markdown: typeof Markdown
    ScrollView: typeof ScrollView
    VirtualList: typeof VirtualList
  }
}

export {}
