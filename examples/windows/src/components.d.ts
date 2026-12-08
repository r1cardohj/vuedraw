import type { Button, Text, View } from '@vuedraw/components'

declare module 'vue' {
  export interface GlobalComponents {
    Button: typeof Button
    Text: typeof Text
    View: typeof View
  }
}

export {}
