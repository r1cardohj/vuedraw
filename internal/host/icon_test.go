package host

import (
	"image"
	"image/color"
	"strconv"
	"testing"
)

const boldSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 4h8a4 4 0 0 1 4 4 4 4 0 0 1-4 4H6z"/><path d="M6 12h9a4 4 0 0 1 4 4 4 4 0 0 1-4 4H6z"/></svg>`

func TestParseSvgAndMask(t *testing.T) {
	id, w, h, err := parseSvg(boldSVG)
	if err != nil {
		t.Fatal(err)
	}
	if id == 0 || w != 24 || h != 24 {
		t.Fatalf("got id=%d size=%vx%v", id, w, h)
	}
	mask, ok := ensureIconMask(id, 32, 32)
	if !ok || len(mask) != 32*32 {
		t.Fatalf("mask ok=%v len=%d", ok, len(mask))
	}
	var ink int
	for _, a := range mask {
		if a > 0 {
			ink++
		}
	}
	if ink < 50 {
		t.Fatalf("expected visible ink, got %d coverage pixels", ink)
	}
}

func TestIconBitmapTintIndependentOfMask(t *testing.T) {
	id, _, _, err := parseSvg(boldSVG)
	if err != nil {
		t.Fatal(err)
	}
	red, ok := ensureIconBitmap(id, 24, 24, "#ff0000ff")
	if !ok {
		t.Fatal("red bitmap")
	}
	blue, ok := ensureIconBitmap(id, 24, 24, "#0000ffff")
	if !ok {
		t.Fatal("blue bitmap")
	}
	if red == blue {
		t.Fatal("tint should change cache key")
	}
	img, ok := cachedImage(red)
	if !ok {
		t.Fatal("missing red cache")
	}
	rgba, ok := img.(*image.RGBA)
	if !ok {
		t.Fatalf("type %T", img)
	}
	var saw color.NRGBA
	for i := 0; i+3 < len(rgba.Pix); i += 4 {
		if rgba.Pix[i+3] > 200 {
			saw = color.NRGBA{R: rgba.Pix[i], G: rgba.Pix[i+1], B: rgba.Pix[i+2], A: rgba.Pix[i+3]}
			break
		}
	}
	if saw.R < 200 || saw.G > 40 || saw.B > 40 {
		t.Fatalf("expected red ink, got %+v", saw)
	}
}

func TestPrepareIconsRewritesToImage(t *testing.T) {
	id, _, _, err := parseSvg(boldSVG)
	if err != nil {
		t.Fatal(err)
	}
	r := &renderer{scale: 2}
	commands := []renderCommand{{
		Kind: "icon", Src: strconv.FormatUint(id, 10), X: 1, Y: 2, Width: 16, Height: 16, Color: "#111827",
	}}
	r.prepareIcons(commands)
	if commands[0].Kind != "image" {
		t.Fatalf("kind = %q", commands[0].Kind)
	}
	if _, ok := cachedImage(commands[0].Src); !ok {
		t.Fatalf("missing bitmap %q", commands[0].Src)
	}
}
