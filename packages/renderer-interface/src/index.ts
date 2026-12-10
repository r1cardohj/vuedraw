export type Length = number | `${number}%` | `${number}px`

export interface Style {
  width?: Length
  height?: Length
  minWidth?: Length
  maxWidth?: Length
  minHeight?: Length
  maxHeight?: Length
  padding?: number
  paddingTop?: number
  paddingRight?: number
  paddingBottom?: number
  paddingLeft?: number
  margin?: number
  marginTop?: number
  marginRight?: number
  marginBottom?: number
  marginLeft?: number
  gap?: number
  flexGrow?: number
  flexShrink?: number
  flexDirection?: 'row' | 'column'
  alignItems?: 'flex-start' | 'center' | 'flex-end' | 'stretch'
  justifyContent?: 'flex-start' | 'center' | 'flex-end'
  /**
   * 'absolute' removes the element from flex flow; its containing block is
   * the parent's padding box, positioned via top/right/bottom/left.
   */
  position?: 'relative' | 'absolute'
  /** Shorthand for top/right/bottom/left; explicit sides win. */
  inset?: Length
  top?: Length
  right?: Length
  bottom?: Length
  left?: Length
  zIndex?: number
  /** 0..1, multiplies into the subtree's colors. Default 1. */
  opacity?: number
  /**
   * Supported functions: translate(x, y), translateX(x), translateY(y),
   * scale(s), scale(sx, sy). Lengths are numbers or px; origin is the
   * element center. Does not affect layout of siblings.
   */
  transform?: string
  /**
   * CSS-style transition shorthand, e.g.
   * 'opacity 200ms ease-out, transform 300ms cubic-bezier(0.2, 0, 0, 1)'.
   * Animatable properties: opacity, transform, backgroundColor, color,
   * borderColor, height, width (or 'all'). Heights and widths interpolate
   * only between explicit numbers/px; auto and percentages jump. Times
   * need ms/s units; easings: linear, ease,
   * ease-in, ease-out, ease-in-out, cubic-bezier(x1, y1, x2, y2). A second
   * time is the delay. Colors mix in Oklab. Runs on native animation
   * frames without re-running Vue; new elements start at their target.
   */
  transition?: string
  /** Runs a native 1200ms indeterminate progress sweep within the parent. */
  indeterminate?: boolean
  /** 'smooth' animates scrollTop prop changes with the native scroll easing. */
  scrollBehavior?: 'auto' | 'smooth'
  overflowY?: 'visible' | 'scroll' | 'hidden'
  /**
   * 'none' skips the element in pointer hit testing; inherits to children,
   * which 'auto' re-enables. Default 'auto'.
   */
  pointerEvents?: 'auto' | 'none'
  /**
   * CSS outer shadows: 'offsetX offsetY blur spread color', comma-separated
   * layers. Lengths are numbers or px; color is #RGB/#RRGGBB/#RRGGBBAA.
   * 'inset' layers are ignored.
   */
  boxShadow?: string
  backgroundColor?: string
  borderRadius?: number
  borderTopLeftRadius?: number
  borderTopRightRadius?: number
  borderBottomLeftRadius?: number
  borderBottomRightRadius?: number
  borderWidth?: number
  borderColor?: string
  borderTopWidth?: number
  borderRightWidth?: number
  borderBottomWidth?: number
  borderLeftWidth?: number
  color?: string
  fontSize?: number
  fontWeight?: number | string
  /** Line height as a multiple of fontSize; 0 takes the font's own spacing. */
  lineHeight?: number
  wrap?: boolean
}

export interface HostElement {
  id?: number
  kind: 'element'
  type: string
  props: Record<string, unknown>
  children: HostNode[]
  parent: HostElement | null
  focus?: () => void
  blur?: () => void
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

export interface DragBounds {
  minX: number
  maxX: number
  minY: number
  maxY: number
}

export interface DragConfig {
  axis?: 'x' | 'y' | 'both'
  bounds?: DragBounds
  snap?: [number, number][]
  duration?: number
  bounce?: number
}

export interface HostDragEvent {
  type: 'start' | 'move' | 'end' | 'settle'
  x: number
  y: number
  vx: number
  vy: number
}

export type AccessibilityRole = 'group' | 'text' | 'button' | 'checkbox' | 'switch' | 'textField' | 'dialog' | 'image' | 'link' | 'scroll'

export interface Accessibility {
  role?: AccessibilityRole
  label?: string
  description?: string
  value?: string
  hidden?: boolean
  disabled?: boolean
  checked?: boolean
  expanded?: boolean
  focusable?: boolean
  tabStop?: boolean
}

export interface NativeNode {
  id: number
  type: string
  src: string
  canvas: string
  text: string
  value: string
  placeholder: string
  spans: string
  cursor: number
  selectionStart: number
  selectionEnd: number
  selectable: boolean | null
  accessibility?: Accessibility
  scrollTop: number
  style: Style
  layout: boolean
  rangeItemHeight: number
  rangeOverscan: number
  drag?: DragConfig
  attach?: AttachConfig
  children: NativeNode[]
}

export interface AttachConfig {
  target: number
  placement?: string
  offset?: number
  edgeMargin?: number
  overlayOffset?: number
  flip?: boolean
  shift?: boolean
}

export interface NativeFrameInput {
  roots: NativeNode[]
  focusedId: number
  focusVisibleId?: number
}

/** Flat node payload for patchTree; children are rebinding separately. */
export type NativeNodePatch = Omit<NativeNode, 'children'>

export interface NativeTreePatch {
  focusedId: number
  focusVisibleId?: number
  upserts: NativeNodePatch[]
  /** parentId -> ordered child ids; "0" means the frame roots. */
  children: Record<string, number[]>
  removes: number[]
}

export interface LayoutEvent {
  id?: number
  x: number
  y: number
  width: number
  height: number
  scrollTop: number
  maxScrollY: number
  /**
   * Nearest scrolling ancestor's visible clip in screen space (mygo-style
   * MadeWhileShown). Present for content-tall lists that do not own scroll.
   */
  clipTop?: number
  clipHeight?: number
}

export interface HostPointerEvent {
  type: 'click' | 'pointerdown' | 'pointerup' | 'pointermove' | 'contextmenu'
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

export interface HostFocusEvent {
  type: 'focus' | 'blur'
  targetId?: number
}

export type AccessibilityAction = 'focus' | 'press' | 'setValue' | 'selectText'

export interface RenderHost {
  setPointerHandler(handler: (event: HostPointerEvent) => void): void
  setWheelHandler(handler: (event: HostWheelEvent) => void): void
  setKeyHandler(handler: (event: HostKeyEvent) => void): void
  setTextInputHandler(handler: (text: string) => void): void
  setResizeHandler(handler: () => void): void
  renderTree(frame: NativeFrameInput): void
  patchTree(patch: NativeTreePatch): void
  setLayoutHandler(handler: (id: number, event: LayoutEvent) => void): void
  setTransitionEndHandler(handler: (id: number) => void): void
  setDragEventHandler(handler: (id: number, event: HostDragEvent) => void): void
  setAccessibilityActionHandler(handler: (id: number, action: AccessibilityAction, value: string) => void): void
}
