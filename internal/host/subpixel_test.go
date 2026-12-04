package host

import (
	"testing"
)

func TestSubpixelGlyphsAcrossPhases(t *testing.T) {
	renderer, err := newRenderer()
	if err != nil {
		t.Fatal(err)
	}
	if renderer.native == nil {
		t.Skip("no native text engine available")
	}
	renderer.native.TextParams()
	layout := renderer.nativeLayout("hello man what can i say", 400, 16, 400, "", 0)
	pen := float32(0)
	subpixel, total := 0, 0
	for _, line := range layout.Lines {
		for _, g := range line.Glyphs {
			gi := renderer.native.Glyph(g.Font, g.ID, 1, pen, 0, true, true)
			if gi.OK {
				total++
				if gi.Subpixel {
					subpixel++
				}
			}
			pen += g.Advance
		}
	}
	if total == 0 {
		t.Fatal("no glyphs rasterized")
	}
	if subpixel == 0 {
		t.Skip("system font smoothing is not ClearType")
	}
	if subpixel < total/2 {
		t.Fatalf("subpixel glyphs = %d of %d, want most of the run", subpixel, total)
	}
}
