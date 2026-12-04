package host

import (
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

// glyphBackground picks the color a glyph lands on: the selection blend
// inside the selected rune range, the command background elsewhere.
func glyphBackground(command renderCommand, g text.Glyph) string {
	if command.SelectionBackground != "" && g.Cluster >= command.SelStart && g.Cluster < command.SelEnd {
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
