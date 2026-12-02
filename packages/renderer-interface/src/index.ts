export type Length = number | `${number}%` | `${number}px`

export interface Style {
  width?: Length
  height?: Length
  padding?: number
  paddingTop?: number
  paddingRight?: number
  paddingBottom?: number
  paddingLeft?: number
  gap?: number
  flexGrow?: number
  flexShrink?: number
  flexDirection?: 'row' | 'column'
  alignItems?: 'flex-start' | 'center' | 'flex-end'
  justifyContent?: 'flex-start' | 'center' | 'flex-end'
  overflowY?: 'visible' | 'scroll'
  backgroundColor?: string
  borderRadius?: number
  color?: string
  fontSize?: number
  fontWeight?: number | string
}

export interface HostElement {
  kind: 'element'
  type: string
  props: Record<string, unknown>
  children: HostNode[]
  parent: HostElement | null
}

export interface HostText {
  kind: 'text'
  text: string
  parent: HostElement | null
}

export interface HostComment {
  kind: 'comment'
  text: string
  parent: HostElement | null
}

export type HostNode = HostElement | HostText | HostComment

export interface Size {
  width: number
  height: number
}

export interface Scrollbar {
  x: number
  y: number
  width: number
  height: number
  hitX: number
  hitWidth: number
  thumbY: number
  thumbHeight: number
}

export interface LayoutBox {
  source: HostElement
  x: number
  y: number
  width: number
  height: number
  style: Style
  scrollTop: number
  maxScrollY: number
  scrollbar: Scrollbar | null
  children: LayoutBox[]
}

export interface RectCommand {
  kind: 'rect'
  x: number
  y: number
  width: number
  height: number
  color: string
  radius: number
  clip?: ClipRect
}

export interface TextCommand {
  kind: 'text'
  text: string
  x: number
  y: number
  color: string
  fontSize: number
  fontWeight: number | string
  clip?: ClipRect
}

export interface ClipRect {
  x: number
  y: number
  width: number
  height: number
}

export type RenderCommand = RectCommand | TextCommand

export interface RenderFrame {
  viewport: Size
  boxes: LayoutBox[]
  commands: RenderCommand[]
  caret?: Caret | null
}

export interface TextMetrics {
  width: number
  height: number
}

export interface Caret {
  x: number
  y: number
  height: number
  fontSize: number
}

export interface LayoutEvent {
  x: number
  y: number
  width: number
  height: number
  scrollTop: number
  maxScrollY: number
}

export interface HostPointerEvent {
  type: 'click' | 'pointerdown' | 'pointerup' | 'pointermove'
  x: number
  y: number
}

export interface PointerEvent extends HostPointerEvent {
  scrollTop?: number
  maxScrollY?: number
  scrollbar?: {
    thumb: boolean
    trackY: number
    trackHeight: number
    thumbY: number
    thumbHeight: number
  }
}

export interface HostWheelEvent {
  type: 'wheel'
  x: number
  y: number
  deltaY: number
}

export interface WheelEvent extends HostWheelEvent {
  scrollTop: number
  maxScrollY: number
}

export interface HostKeyEvent {
  type: 'keydown'
  key: string
}

export interface RenderHost {
  getViewport(): Size
  measureText(text: string, style: Style): TextMetrics
  render(frame: RenderFrame): void
  setPointerHandler(handler: (event: HostPointerEvent) => void): void
  setWheelHandler(handler: (event: HostWheelEvent) => void): void
  setKeyHandler(handler: (event: HostKeyEvent) => void): void
  setTextInputHandler(handler: (text: string) => void): void
  setResizeHandler(handler: () => void): void
}
