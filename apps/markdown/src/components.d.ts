import type { Button, Input, ScrollView, Text, TextArea, View, VirtualList } from '@vuedraw/components'

declare module 'vue' {
  export interface GlobalComponents {
    Button: typeof Button
    Input: typeof Input
    ScrollView: typeof ScrollView
    TextArea: typeof TextArea
    Text: typeof Text
    View: typeof View
    VirtualList: typeof VirtualList
  }
}

export {}
