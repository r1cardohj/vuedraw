import type { Button, CheckBox, Input, Markdown, ScrollView, Text, TextArea, View, VirtualList } from '@vuedraw/components'

declare module 'vue' {
  export interface GlobalComponents {
    Button: typeof Button
    CheckBox: typeof CheckBox
    Input: typeof Input
    Markdown: typeof Markdown
    ScrollView: typeof ScrollView
    TextArea: typeof TextArea
    Text: typeof Text
    View: typeof View
    VirtualList: typeof VirtualList
  }
}

export {}
