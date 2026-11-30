import type { Button, Input, Text, View } from '@vuedraw/components'

declare module 'vue' {
  export interface GlobalComponents {
    Button: typeof Button
    Input: typeof Input
    Text: typeof Text
    View: typeof View
  }
}

export {}
