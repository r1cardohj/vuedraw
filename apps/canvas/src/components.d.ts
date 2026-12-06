import type { Canvas, ContextMenu, PopperHost, Text, ToastHost, View } from '@vuedraw/components'

declare module 'vue' {
  export interface GlobalComponents {
    View: typeof View
    Text: typeof Text
    Canvas: typeof Canvas
    ContextMenu: typeof ContextMenu
    PopperHost: typeof PopperHost
    ToastHost: typeof ToastHost
  }
}

export {}