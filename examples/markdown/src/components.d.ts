import type {
  Button,
  Dialog,
  Markdown,
  ScrollView,
  Text,
  TextArea,
  ToastHost,
  View,
} from '@vuedraw/components'

declare module 'vue' {
  export interface GlobalComponents {
    Button: typeof Button
    Dialog: typeof Dialog
    Markdown: typeof Markdown
    ScrollView: typeof ScrollView
    TextArea: typeof TextArea
    Text: typeof Text
    ToastHost: typeof ToastHost
    View: typeof View
  }
}

export {}
