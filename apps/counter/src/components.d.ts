import type { Button, Input, Text, View } from '@vuedraw/components'

declare module 'vue' {
  export interface GlobalComponents {
    View: typeof View
    Text: typeof Text
    Button: typeof Button
    Input: typeof Input
  }
}

export {}
