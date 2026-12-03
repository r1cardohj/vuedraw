package host

import (
	"image"
	"image/color"
	"math"

	"github.com/r1cardohj/vuedraw/internal/scene"
	"github.com/r1cardohj/vuedraw/internal/text"
)

func (r *renderer) initNativeText() {
	sys := text.New()
	if err := sys.RegisterFont(regularFont, "Inter"); err != nil {
			return
	}
	if err := sys.RegisterFont(semiBoldFont, "Inter"); err != nil {
			return
	}
	if probe := sys.Layout(text.Params{Text: "A", Style: textStyle(16, 400)}); probe.Width <= 0 {
			return
	}
	r.native = sys
}

func textStyle(fontSize float64, weight any) text.Style {
	return text.Style{
		Family: "Inter",
		Size:   float32(fontSize),
		Weight: int(fontWeightValue(weight)),
	}
}

// graphemeBoundaries returns the UTF-16 offsets of grapheme cluster starts
// and the end of value, as text.Boundaries finds them.
func graphemeBoundaries(value string) []int {
	runes := []rune(value)
	var b text.Boundaries
	b.Reset(runes)
	offsets := b.GraphemeOffsets()
	units := make([]int, len(offsets))
u := 0
	ri := 0
	for k, offset := range offsets {
		for ri < offset {
			if runes[ri] > 0xffff {
				u += 2
			} else {
				u++
			}
			ri++
		}
		units[k] = u
	}
	return units
}

func (r *renderer) measureSizeNative(content string, fontSize float64, weight any) size {
	layout := r.native.Layout(text.Params{Text: content, Style: textStyle(fontSize, weight), KeepSpaces: true})
	height := float64(layout.Height)
	if height < fontSize*1.2 {
		height = fontSize * 1.2
	}
	return size{Width: float64(layout.Width), Height: height}
}

func (r *renderer) drawTextNative(target *image.RGBA, command renderCommand) {
	layout := r.native.Layout(text.Params{Text: command.Text, Style: textStyle(command.FontSize, command.FontWeight), KeepSpaces: true})
	if len(layout.Lines) == 0 {
		return
	}
	clr := parseColor(command.Color)
	shade := text.ShadeOf(clr.R, clr.G, clr.B)
	bounds := clipBounds(target, command.Clip)
	offsetY := command.Y - float64(layout.Lines[0].Baseline)
	for i := range layout.Lines {
		line := &layout.Lines[i]
		baseline := float32(r.native.Baseline(float32(offsetY + float64(line.Baseline))))
		for _, g := range line.Glyphs {
			if g.Object {
				continue
			}
			pen := command.X + float64(g.X)
			gi := r.native.Glyph(g.Font, g.ID, 1, float32(pen), shade, false)
					if !gi.OK {
				continue
			}
			x := int(math.Floor(pen)) + int(gi.Left)
			y := int(baseline) + int(gi.Top)
			blitGlyph(target, bounds, r.native.MaskAtlas, r.native.ColorAtlas, gi, x, y, clr)
		}
	}
}

// blitGlyph composites a rasterized glyph: color atlas pixels are
// premultiplied RGBA, mask atlas pixels are coverage scaled by clr.
func blitGlyph(target *image.RGBA, bounds image.Rectangle, maskAtlas, colorAtlas *scene.Atlas, gi text.GlyphImage, x, y int, clr color.NRGBA) {
	rect := image.Rect(x, y, x+int(gi.W), y+int(gi.H)).Intersect(bounds)
	if rect.Empty() || clr.A == 0 {
		return
	}
	atlas := maskAtlas
	if gi.Colored || gi.Subpixel {
		atlas = colorAtlas
	}
	for py := rect.Min.Y; py < rect.Max.Y; py++ {
		row := (int(gi.Y)+py-y)*atlas.W + int(gi.X)
		dst := target.PixOffset(rect.Min.X, py)
		for px := rect.Min.X; px < rect.Max.X; px++ {
			var src color.NRGBA
			if gi.Colored {
				p := atlas.Pix[(row+px-x)*4:]
				src = color.NRGBAModel.Convert(color.RGBA{R: p[0], G: p[1], B: p[2], A: p[3]}).(color.NRGBA)
			} else {
				var cov byte
				if gi.Subpixel {
					p := atlas.Pix[(row+px-x)*4:]
					cov = max(p[0], p[1], p[2])
				} else {
					cov = atlas.Pix[row+px-x]
				}
				src = color.NRGBA{R: clr.R, G: clr.G, B: clr.B, A: uint8(uint16(cov) * uint16(clr.A) / 255)}
			}
			if src.A == 0 {
				dst += 4
				continue
			}
			blendNRGBA(target.Pix[dst:dst+4], src)
			dst += 4
		}
	}
}

// blendNRGBA draws src over a premultiplied RGBA destination pixel.
func blendNRGBA(dst []byte, src color.NRGBA) {
	if src.A == 255 {
		dst[0] = src.R
		dst[1] = src.G
		dst[2] = src.B
		dst[3] = 255
		return
	}
	a := uint32(src.A)
	inv := 255 - a
	dst[0] = byte((uint32(src.R)*a + uint32(dst[0])*inv) / 255)
	dst[1] = byte((uint32(src.G)*a + uint32(dst[1])*inv) / 255)
	dst[2] = byte((uint32(src.B)*a + uint32(dst[2])*inv) / 255)
	dst[3] = byte((a*255 + uint32(dst[3])*inv) / 255)
}
