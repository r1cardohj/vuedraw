import type { Button, Input, ScrollView, Text, View, VirtualList } from '@vuedraw/components'

declare module 'vue' {
  export interface GlobalComponents {
    View: typeof View
    Text: typeof Text
    Button: typeof Button
    Input: typeof Input
    ScrollView: typeof ScrollView
    VirtualList: typeof VirtualList
  }
}

export {}
