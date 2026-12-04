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
  wrap?: boolean
}

export interface HostElement {
  id?: number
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

export interface NativeNode {
  id: number
  type: string
  src: string
  text: string
  value: string
  placeholder: string
  spans: string
  cursor: number
  selectionStart: number
  selectionEnd: number
  scrollTop: number
  style: Style
  layout: boolean
  rangeItemHeight: number
  rangeOverscan: number
  children: NativeNode[]
}

export interface NativeFrameInput {
  roots: NativeNode[]
  focusedId: number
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
  targetId?: number
  textOffset?: number
  clickCount?: number
}

export interface HostWheelEvent {
  type: 'wheel'
  x: number
  y: number
  deltaY: number
  targetId?: number
  scrollTop?: number
  maxScrollY?: number
}

export interface WheelEvent extends HostWheelEvent {
  scrollTop: number
  maxScrollY: number
}

export interface HostKeyEvent {
  type: 'keydown'
  key: string
  ctrlKey: boolean
  metaKey: boolean
  shiftKey: boolean
}

export interface RenderHost {
  setPointerHandler(handler: (event: HostPointerEvent) => void): void
  setWheelHandler(handler: (event: HostWheelEvent) => void): void
  setKeyHandler(handler: (event: HostKeyEvent) => void): void
  setTextInputHandler(handler: (text: string) => void): void
  setResizeHandler(handler: () => void): void
  renderTree(frame: NativeFrameInput): void
  setLayoutHandler(handler: (id: number, event: LayoutEvent) => void): void
}
