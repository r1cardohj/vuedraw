import CanvasKitInit, {
  type Canvas,
  type CanvasKit,
  type Font,
  type Surface,
  type Typeface,
} from 'canvaskit-wasm'
import interRegularUrl from '@expo-google-fonts/inter/400Regular/Inter_400Regular.ttf?url'
import interSemiBoldUrl from '@expo-google-fonts/inter/600SemiBold/Inter_600SemiBold.ttf?url'
import wasmUrl from 'canvaskit-wasm/bin/canvaskit.wasm?url'
import type {
  HostPointerEvent,
  RenderCommand,
  RenderFrame,
  RenderHost,
  Size,
  Style,
  TextMetrics,
} from '@vuedraw/renderer-interface'

class CanvasKitHost implements RenderHost {
  private surface: Surface | null = null
  private frame: RenderFrame | null = null
  private animationFrame: number | null = null
  private pointerHandler: ((event: HostPointerEvent) => void) | null = null
  private resizeHandler: (() => void) | null = null
  private readonly fonts = new Map<string, Font>()

  constructor(
    private readonly canvas: HTMLCanvasElement,
    private readonly kit: CanvasKit,
    private readonly regularTypeface: Typeface,
    private readonly semiBoldTypeface: Typeface,
  ) {
    canvas.addEventListener('pointerup', (event) => {
      const bounds = canvas.getBoundingClientRect()
      this.pointerHandler?.({
        type: 'click',
        x: event.clientX - bounds.left,
        y: event.clientY - bounds.top,
      })
    })

    const resizeObserver = new ResizeObserver(() => this.resizeHandler?.())
    resizeObserver.observe(canvas)
  }

  getViewport(): Size {
    const bounds = this.canvas.getBoundingClientRect()
    return {
      width: bounds.width || 300,
      height: bounds.height || 150,
    }
  }

  measureText(text: string, style: Style): TextMetrics {
    const fontSize = style.fontSize ?? 16
    const font = this.getFont(fontSize, style.fontWeight)
    const glyphs = font.getGlyphIDs(text)
    const widths = font.getGlyphWidths(glyphs)
    const metrics = font.getMetrics()
    return {
      width: widths.reduce((total, width) => total + width, 0),
      height: Math.max(fontSize * 1.2, metrics.descent - metrics.ascent),
    }
  }

  render(frame: RenderFrame): void {
    this.frame = frame
    if (this.animationFrame !== null) return
    this.animationFrame = requestAnimationFrame(() => {
      this.animationFrame = null
      if (this.frame) this.draw(this.frame)
    })
  }

  setPointerHandler(handler: (event: HostPointerEvent) => void): void {
    this.pointerHandler = handler
  }

  setResizeHandler(handler: () => void): void {
    this.resizeHandler = handler
  }

  private getFont(size: number, weight: number | string = 400): Font {
    const resolvedWeight = Number(weight) >= 600 ? 600 : 400
    const key = `${resolvedWeight}:${size}`
    let font = this.fonts.get(key)
    if (!font) {
      const typeface = resolvedWeight === 600 ? this.semiBoldTypeface : this.regularTypeface
      font = new this.kit.Font(typeface, size)
      this.fonts.set(key, font)
    }
    return font
  }

  private draw(frame: RenderFrame): void {
    const ratio = window.devicePixelRatio || 1
    const pixelWidth = Math.max(1, Math.round(frame.viewport.width * ratio))
    const pixelHeight = Math.max(1, Math.round(frame.viewport.height * ratio))

    if (this.canvas.width !== pixelWidth || this.canvas.height !== pixelHeight) {
      this.canvas.width = pixelWidth
      this.canvas.height = pixelHeight
      this.surface?.delete()
      this.surface = null
    }

    this.surface ??= this.kit.MakeCanvasSurface(this.canvas)
    if (!this.surface) throw new Error('Unable to create a CanvasKit surface')

    const canvas = this.surface.getCanvas()
    canvas.save()
    canvas.scale(ratio, ratio)
    canvas.clear(this.kit.parseColorString('#f3f4f6'))
    frame.commands.forEach((command) => this.drawCommand(canvas, command))
    canvas.restore()
    this.surface.flush()
  }

  private drawCommand(canvas: Canvas, command: RenderCommand): void {
    const paint = new this.kit.Paint()
    paint.setAntiAlias(true)
    paint.setColor(this.kit.parseColorString(command.color))

    if (command.kind === 'rect') {
      const rect = this.kit.LTRBRect(
        command.x,
        command.y,
        command.x + command.width,
        command.y + command.height,
      )
      if (command.radius > 0) {
        canvas.drawRRect(this.kit.RRectXY(rect, command.radius, command.radius), paint)
      } else {
        canvas.drawRect(rect, paint)
      }
    } else {
      canvas.drawText(command.text, command.x, command.y, paint, this.getFont(command.fontSize, command.fontWeight))
    }

    paint.delete()
  }
}

async function loadTypeface(kit: CanvasKit, url: string): Promise<Typeface> {
  const response = await fetch(url)
  if (!response.ok) throw new Error(`Unable to load font: ${url}`)
  const typeface = kit.Typeface.MakeFreeTypeFaceFromData(await response.arrayBuffer())
  if (!typeface) throw new Error(`Unable to parse font: ${url}`)
  return typeface
}

export async function createCanvasKitHost(canvas: HTMLCanvasElement): Promise<RenderHost> {
  const kit = await CanvasKitInit({
    locateFile: (file) => file.endsWith('.wasm') ? wasmUrl : file,
  })
  const [regularTypeface, semiBoldTypeface] = await Promise.all([
    loadTypeface(kit, interRegularUrl),
    loadTypeface(kit, interSemiBoldUrl),
  ])
  return new CanvasKitHost(canvas, kit, regularTypeface, semiBoldTypeface)
}
