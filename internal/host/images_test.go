package host

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"testing"
)

func TestImageLoadAndDraw(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	draw.Draw(src, src.Bounds(), image.NewUniform(color.NRGBA{R: 200, G: 30, B: 30, A: 255}), image.Point{}, draw.Src)
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		t.Fatal(err)
	}
	url := "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	img, err := loadImage(url)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 2 || img.Bounds().Dy() != 2 {
		t.Fatalf("bounds = %v", img.Bounds())
	}
	target := image.NewRGBA(image.Rect(0, 0, 20, 20))
	draw.Draw(target, target.Bounds(), image.NewUniform(color.NRGBA{R: 255, G: 255, B: 255, A: 255}), image.Point{}, draw.Src)
	drawImage(target, renderCommand{Kind: "image", Src: url, X: 5, Y: 5, Width: 10, Height: 10})
	i := 10*target.Stride + 10*4
	if target.Pix[i] < 150 || target.Pix[i+1] > 100 {
		t.Fatalf("image pixel = %v, want red", target.Pix[i:i+4])
	}
	i = 1*target.Stride + 1*4
	if target.Pix[i] != 255 {
		t.Fatal("image drew outside its rect")
	}
}

func TestNativeSpanUnderlineHover(t *testing.T) {
	renderer, err := newRenderer()
	if err != nil {
		t.Fatal(err)
	}
	if renderer.native == nil {
		t.Skip("no native text engine available")
	}
	const spans = `[{"end":4},{"end":8,"color":"#0969da","url":"https://example.com"},{"end":12}]`
	count := func(hover int) int {
		target := image.NewRGBA(image.Rect(0, 0, 300, 60))
		draw.Draw(target, target.Bounds(), image.NewUniform(color.NRGBA{R: 255, G: 255, B: 255, A: 255}), image.Point{}, draw.Src)
		renderer.drawTextNative(target, renderCommand{
			Kind: "text", X: 10, Y: 30, Text: "see docs now",
			Color: "#111827", FontSize: 16, FontWeight: 400, Spans: spans, HoverSpan: hover,
		})
		blue := 0
		for y := 0; y < 60; y++ {
			for x := 0; x < 300; x++ {
				i := y*target.Stride + x*4
				r, g, b := target.Pix[i], target.Pix[i+1], target.Pix[i+2]
				if b > 150 && b > r+40 && g < b {
					blue++
				}
			}
		}
		return blue
	}
	plain, hovered := count(-1), count(1)
	if plain == 0 {
		t.Fatal("link color not drawn")
	}
	if hovered <= plain {
		t.Fatalf("hover underline not drawn: plain=%d hovered=%d", plain, hovered)
	}
}

func TestNativeSpanStrikethrough(t *testing.T) {
	renderer, err := newRenderer()
	if err != nil {
		t.Fatal(err)
	}
	if renderer.native == nil {
		t.Skip("no native text engine available")
	}
	paint := func(spans string) *image.RGBA {
		target := image.NewRGBA(image.Rect(0, 0, 200, 60))
		draw.Draw(target, target.Bounds(), image.NewUniform(color.NRGBA{R: 255, G: 255, B: 255, A: 255}), image.Point{}, draw.Src)
		renderer.drawTextNative(target, renderCommand{
			Kind: "text", X: 10, Y: 30, Text: "ooo",
			Color: "#000000", FontSize: 32, FontWeight: 400, Spans: spans,
		})
		return target
	}
	plain := paint(`[{"end":3}]`)
	struck := paint(`[{"end":3,"strikethrough":true}]`)
	// Glyphs used to paint after decorations and hide the strike. Count
	// pixels that are darker with strikethrough (including through the
	// counters of "o", not only letter gaps).
	darker := 0
	for y := 0; y < 60; y++ {
		for x := 0; x < 200; x++ {
			pi := y*plain.Stride + x*4
			si := y*struck.Stride + x*4
			if struck.Pix[si] < plain.Pix[pi] {
				darker++
			}
		}
	}
	if darker < 40 {
		t.Fatalf("strikethrough not visible over glyphs: darker=%d", darker)
	}
}
