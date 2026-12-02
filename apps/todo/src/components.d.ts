import type { Button, Input, ScrollView, Text, View, VirtualList } from '@vuedraw/components'

declare module 'vue' {
  export interface GlobalComponents {
    Button: typeof Button
    Input: typeof Input
    ScrollView: typeof ScrollView
    VirtualList: typeof VirtualList
    Text: typeof Text
    View: typeof View
  }
}

export {}
