import type { Button, CheckBox, Input, ScrollView, Text, View, VirtualList } from '@vuedraw/components'

declare module 'vue' {
  export interface GlobalComponents {
    View: typeof View
    Text: typeof Text
    Button: typeof Button
    CheckBox: typeof CheckBox
    Input: typeof Input
    ScrollView: typeof ScrollView
    VirtualList: typeof VirtualList
  }
}

export {}
