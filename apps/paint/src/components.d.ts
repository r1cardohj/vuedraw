import type { Button, Canvas, ContextMenu, PopperHost, Slider, Switch, Text, ToastHost, View } from '@vuedraw/components'

declare module 'vue' {
  export interface GlobalComponents {
    View: typeof View
    Text: typeof Text
    Button: typeof Button
    Canvas: typeof Canvas
    ContextMenu: typeof ContextMenu
    Slider: typeof Slider
    Switch: typeof Switch
    PopperHost: typeof PopperHost
    ToastHost: typeof ToastHost
  }
}

export {}