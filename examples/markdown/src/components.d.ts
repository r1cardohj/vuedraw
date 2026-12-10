import type {
  Button,
  CheckBox,
  Input,
  Markdown,
  PopperHost,
  ScrollView,
  Text,
  TextArea,
  Toolbar,
  ToolbarButton,
  ToolbarSeparator,
  View,
  VirtualList,
} from '@vuedraw/components'

declare module 'vue' {
  export interface GlobalComponents {
    Button: typeof Button
    CheckBox: typeof CheckBox
    Input: typeof Input
    Markdown: typeof Markdown
    PopperHost: typeof PopperHost
    ScrollView: typeof ScrollView
    TextArea: typeof TextArea
    Text: typeof Text
    Toolbar: typeof Toolbar
    ToolbarButton: typeof ToolbarButton
    ToolbarSeparator: typeof ToolbarSeparator
    View: typeof View
    VirtualList: typeof VirtualList
  }
}

export {}
