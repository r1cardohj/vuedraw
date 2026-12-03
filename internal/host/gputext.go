package host

import (
	"math"

	"github.com/r1cardohj/vuedraw/internal/text"
)

func nativeGlyphKey(command renderCommand, g text.Glyph, scale float64, subX int) glyphKey {
	return glyphKey{
		size:       int(math.Round(command.FontSize * 64 * scale)),
		nativeFont: g.Font,
		nativeID:   g.ID,
		nativeSubX: subX,
	}
}

// nativeGlyphPixels copies a rasterized glyph out of the text system's
// atlases: color glyphs stay premultiplied RGBA, subpixel coverage collapses
// to a single coverage mask.
func nativeGlyphPixels(r *renderer, gi text.GlyphImage) ([]byte, bool) {
	w, h := int(gi.W), int(gi.H)
	if w <= 0 || h <= 0 {
		return nil, false
	}
	if gi.Colored {
		atlas := r.native.ColorAtlas
		pix := make([]byte, w*h*4)
		for y := 0; y < h; y++ {
			src := (int(gi.Y)+y)*atlas.W*4 + int(gi.X)*4
			copy(pix[y*w*4:(y+1)*w*4], atlas.Pix[src:src+w*4])
		}
		return pix, true
	}
	pix := make([]byte, w*h)
	if gi.Subpixel {
		atlas := r.native.ColorAtlas
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				p := atlas.Pix[((int(gi.Y)+y)*atlas.W+int(gi.X)+x)*4:]
				pix[y*w+x] = max(p[0], p[1], p[2])
			}
		}
		return pix, false
	}
	atlas := r.native.MaskAtlas
	for y := 0; y < h; y++ {
		src := (int(gi.Y)+y)*atlas.W + int(gi.X)
		copy(pix[y*w:(y+1)*w], atlas.Pix[src:src+w])
	}
	return pix, false
}
