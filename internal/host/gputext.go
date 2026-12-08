package host

import (
	"fmt"
	"math"

	"github.com/r1cardohj/vuedraw/internal/text"
)

func nativeGlyphKey(command renderCommand, g text.Glyph, scale float64, subX int, shade text.Shade) glyphKey {
	return glyphKey{
		size:        int(math.Round(command.FontSize * 64 * scale)),
		nativeFont:  g.Font,
		nativeID:    g.ID,
		nativeSubX:  subX,
		nativeLCD:   command.Opaque,
		nativeShade: shade,
	}
}

// spanColor returns the color override of the span holding g's cluster,
// or "" when the text's own color stands.
func spanColor(spans []text.Span, g text.Glyph) string {
	if sp := text.SpanOf(spans, g.Cluster); sp != nil {
		return sp.Color
	}
	return ""
}

func selectedSpanBackground(background string) string {
	const alpha = 0x66 / 255.0
	base := parseColor(background)
	selection := [3]uint8{0x00, 0x7a, 0xff}
	out := [3]uint8{}
	for i, channel := range []uint8{base.R, base.G, base.B} {
		out[i] = uint8(math.Round(float64(channel)*(1-alpha) + float64(selection[i])*alpha))
	}
	return fmt.Sprintf("#%02x%02x%02x", out[0], out[1], out[2])
}

// glyphBackground picks the color a glyph lands on: the selection blend
// inside the selected rune range, the span or command background elsewhere.
func glyphBackground(command renderCommand, g text.Glyph, spans []text.Span) string {
	selected := command.SelectionBackground != "" && g.Cluster >= command.SelStart && g.Cluster < command.SelEnd
	if span := text.SpanOf(spans, g.Cluster); span != nil && span.Background != "" {
		if selected {
			return selectedSpanBackground(span.Background)
		}
		return span.Background
	}
	if selected {
		return command.SelectionBackground
	}
	return command.Background
}

func nativeGlyphPhase(r *renderer, f *text.Font, scale, pen float32, opaque bool) int {
	origin := r.native.Origin(f, scale, pen, opaque)
	return int((origin - float32(math.Floor(float64(origin)))) * 256)
}

// nativeGlyphPixels copies a rasterized glyph out of the text system's
// atlases: color glyphs stay premultiplied RGBA, subpixel glyphs keep the
// coverage of each pixel's red, green and blue subpixels.
func nativeGlyphPixels(r *renderer, gi text.GlyphImage) ([]byte, bool, bool) {
	w, h := int(gi.W), int(gi.H)
	if w <= 0 || h <= 0 {
		return nil, false, false
	}
	if gi.Colored || gi.Subpixel {
		atlas := r.native.ColorAtlas
		pix := make([]byte, w*h*4)
		for y := 0; y < h; y++ {
			src := (int(gi.Y)+y)*atlas.W*4 + int(gi.X)*4
			copy(pix[y*w*4:(y+1)*w*4], atlas.Pix[src:src+w*4])
		}
		return pix, true, gi.Subpixel
	}
	pix := make([]byte, w*h)
	atlas := r.native.MaskAtlas
	for y := 0; y < h; y++ {
		src := (int(gi.Y)+y)*atlas.W + int(gi.X)
		copy(pix[y*w:(y+1)*w], atlas.Pix[src:src+w])
	}
	return pix, false, false
}
