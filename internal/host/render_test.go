package host

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"
)

func TestParseColor(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  color.NRGBA
	}{
		{name: "six digit", value: "#2563eb", want: color.NRGBA{R: 37, G: 99, B: 235, A: 255}},
		{name: "without hash", value: "008080", want: color.NRGBA{G: 128, B: 128, A: 255}},
		{name: "shorthand", value: "#abc", want: color.NRGBA{R: 170, G: 187, B: 204, A: 255}},
		{name: "empty", value: "", want: color.NRGBA{A: 255}},
		{name: "alpha", value: "#11223344", want: color.NRGBA{R: 17, G: 34, B: 51, A: 68}},
		{name: "shorthand alpha", value: "#abcd", want: color.NRGBA{R: 170, G: 187, B: 204, A: 221}},
		{name: "unsupported length", value: "#11223", want: color.NRGBA{A: 255}},
		{name: "invalid digit", value: "#gg0000", want: color.NRGBA{A: 255}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := parseColor(test.value); got != test.want {
				t.Fatalf("parseColor(%q) = %#v, want %#v", test.value, got, test.want)
			}
		})
	}
}

func TestFontWeightValue(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  float64
	}{
		{name: "JSON number", value: float64(600), want: 600},
		{name: "integer", value: int(600), want: 600},
		{name: "int64 integer", value: int64(600), want: 600},
		{name: "numeric string", value: "500", want: 500},
		{name: "missing", value: nil, want: 400},
		{name: "unsupported type", value: true, want: 400},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := fontWeightValue(test.value); got != test.want {
				t.Fatalf("fontWeightValue(%v) = %v, want %v", test.value, got, test.want)
			}
		})
	}
}

func TestMeasureTextAndCacheFaces(t *testing.T) {
	if regularFont == nil {
		t.Skip("fallback fonts are not embedded; build with -tags vuedraw_fontfallback")
	}
	renderer, err := newRenderer()
	if err != nil {
		t.Fatalf("newRenderer: %v", err)
	}
	renderer.native = nil

	var narrow size
	if err := json.Unmarshal([]byte(renderer.measureText("Hi", 16, 400)), &narrow); err != nil {
		t.Fatalf("decode narrow text metrics: %v", err)
	}
	var wide size
	if err := json.Unmarshal([]byte(renderer.measureText("Hello world", 16, 400)), &wide); err != nil {
		t.Fatalf("decode wide text metrics: %v", err)
	}

	if narrow.Width <= 0 || narrow.Height < 16*1.2 {
		t.Fatalf("invalid narrow text metrics: %+v", narrow)
	}
	if wide.Width <= narrow.Width {
		t.Fatalf("wide text width %v should exceed narrow text width %v", wide.Width, narrow.Width)
	}

	renderer.measureText("Hi", 16, 400)
	renderer.measureText("Hi", 16, 600)
	if got := len(renderer.regularFaces); got != 1 {
		t.Fatalf("regular face cache contains %d entries, want 1", got)
	}
	if got := len(renderer.semiBoldFaces); got != 1 {
		t.Fatalf("semibold face cache contains %d entries, want 1", got)
	}
}

func TestMeasureTextFallback(t *testing.T) {
	if regularFont == nil {
		t.Skip("fallback fonts are not embedded; build with -tags vuedraw_fontfallback")
	}
	renderer, err := newRenderer()
	if err != nil {
		t.Fatalf("newRenderer: %v", err)
	}
	renderer.native = nil
	renderer.loadFallbacks()
	if len(renderer.fallbackRegular) == 0 {
		t.Skip("no system fallback font available")
	}

	var cjk size
	if err := json.Unmarshal([]byte(renderer.measureText("你好世界", 16, 400)), &cjk); err != nil {
		t.Fatalf("decode cjk metrics: %v", err)
	}
	if cjk.Width < 60 || cjk.Width > 68 {
		t.Fatalf("cjk width %v, want four full-width glyphs near 64", cjk.Width)
	}

	var latin size
	json.Unmarshal([]byte(renderer.measureText("A", 16, 400)), &latin)
	var mixed size
	json.Unmarshal([]byte(renderer.measureText("A你", 16, 400)), &mixed)
	if mixed.Width <= latin.Width || mixed.Width >= latin.Width+cjk.Width/4+2 {
		t.Fatalf("mixed width %v should combine latin %v and one cjk glyph", mixed.Width, latin.Width)
	}
}

func TestRasterizeTextFallback(t *testing.T) {
	if regularFont == nil {
		t.Skip("fallback fonts are not embedded; build with -tags vuedraw_fontfallback")
	}
	renderer, err := newRenderer()
	if err != nil {
		t.Fatalf("newRenderer: %v", err)
	}
	renderer.native = nil
	renderer.loadFallbacks()
	if len(renderer.fallbackRegular) == 0 {
		t.Skip("no system fallback font available")
	}
	renderer.viewport = size{Width: 120, Height: 40}
	renderer.frame = renderFrame{Commands: []renderCommand{
		{Kind: "text", X: 10, Y: 30, Text: "你好", FontSize: 20, FontWeight: 400, Color: "#111827"},
	}}

	buffer := renderer.rasterize()
	ink := 0
	for index := 0; index < len(buffer.Pixels); index += 4 {
		if buffer.Pixels[index] < 200 && buffer.Pixels[index+1] < 200 {
			ink++
		}
	}
	if ink < 30 {
		t.Fatalf("cjk text produced %d ink pixels, want visible glyphs", ink)
	}
}

func TestRasterizeRect(t *testing.T) {
	renderer, err := newRenderer()
	if err != nil {
		t.Fatalf("newRenderer: %v", err)
	}
	renderer.viewport = size{Width: 4, Height: 2}
	renderer.frame = renderFrame{Commands: []renderCommand{
		{Kind: "rect", X: 0, Y: 0, Width: 2, Height: 2, Color: "#ff0000"},
	}}

	buffer := renderer.rasterize()
	if buffer.Width != 4 || buffer.Height != 2 || len(buffer.Pixels) != 4*2*4 {
		t.Fatalf("unexpected frame buffer dimensions: %dx%d, %d bytes", buffer.Width, buffer.Height, len(buffer.Pixels))
	}

	assertPixel := func(x, y int, want [4]byte) {
		t.Helper()
		offset := (y*buffer.Width + x) * 4
		got := [4]byte(buffer.Pixels[offset : offset+4])
		if got != want {
			t.Fatalf("pixel (%d,%d) = %v, want %v", x, y, got, want)
		}
	}
	assertPixel(0, 0, [4]byte{0, 0, 255, 255})
	assertPixel(1, 1, [4]byte{0, 0, 255, 255})
	assertPixel(2, 0, [4]byte{246, 244, 243, 255})
}

func TestDrawRectPerCornerRadii(t *testing.T) {
	target := image.NewRGBA(image.Rect(0, 0, 20, 20))
	drawRect(target, renderCommand{Kind: "rect", X: 0, Y: 0, Width: 20, Height: 20, Color: "#ff0000", Radii: [4]float64{6, 0, 0, 0}})
	filled := func(x, y int) bool {
		i := y*target.Stride + x*4
		return target.Pix[i] > 200 && target.Pix[i+3] > 200
	}
	if filled(0, 0) {
		t.Fatal("rounded top-left corner painted")
	}
	for _, p := range [][2]int{{19, 0}, {0, 19}, {19, 19}, {10, 10}} {
		if !filled(p[0], p[1]) {
			t.Fatalf("square corner or interior unpainted at %v", p)
		}
	}
}

func TestDrawRoundedRectMatchesPixelCoverage(t *testing.T) {
	commands := []renderCommand{
		{Kind: "rect", X: 1, Y: 2, Width: 35, Height: 30, Color: "#ff0000", Radius: 6},
		{Kind: "rect", X: 2.2, Y: 3.1, Width: 30.7, Height: 25.4, Color: "#11223388", Radii: [4]float64{2, 4, 6, 8}},
		{Kind: "rect", X: 4, Y: 5, Width: 8, Height: 10, Color: "#00ff00", Radius: 8},
		{Kind: "rect", X: 2, Y: 3, Width: 32, Height: 28, Color: "#0000ff", Radii: [4]float64{8, 2, 6, 4}, Clip: &clipRect{X: 5, Y: 6, Width: 20, Height: 15}},
	}
	for i, command := range commands {
		got := image.NewRGBA(image.Rect(0, 0, 48, 48))
		want := image.NewRGBA(image.Rect(0, 0, 48, 48))
		drawRect(got, command)
		bounds := image.Rect(
			int(command.X), int(command.Y),
			int(math.Ceil(command.X+command.Width)), int(math.Ceil(command.Y+command.Height)),
		).Intersect(clipBounds(want, command.Clip))
		clr := parseColor(command.Color)
		radii := command.Radii
		if radii == ([4]float64{}) {
			radii = [4]float64{command.Radius, command.Radius, command.Radius, command.Radius}
		}
		centerX := command.X + command.Width/2
		centerY := command.Y + command.Height/2
		limit := math.Min(command.Width, command.Height) / 2
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				dx := float64(x) + 0.5 - centerX
				dy := float64(y) + 0.5 - centerY
				radius := radii[0]
				if dx >= 0 {
					radius = radii[1]
				}
				if dy >= 0 {
					if dx >= 0 {
						radius = radii[3]
					} else {
						radius = radii[2]
					}
				}
				radius = math.Min(radius, limit)
				if alpha := coverage(dx, dy, command.Width/2, command.Height/2, radius); alpha > 0 {
					blendPixel(want, x, y, clr, alpha)
				}
			}
		}
		if !bytes.Equal(got.Pix, want.Pix) {
			for offset := range got.Pix {
				if got.Pix[offset] != want.Pix[offset] {
					pixel := offset / 4
					t.Fatalf("command %d differs at (%d,%d) channel %d: got %d want %d", i, pixel%48, pixel/48, offset%4, got.Pix[offset], want.Pix[offset])
				}
			}
		}
	}
}

func TestDrawRectBorderOnly(t *testing.T) {
	target := image.NewRGBA(image.Rect(0, 0, 20, 20))
	draw.Draw(target, target.Bounds(), image.NewUniform(color.NRGBA{R: 255, G: 255, B: 255, A: 255}), image.Point{}, draw.Src)
	drawRect(target, renderCommand{Kind: "rect", X: 0, Y: 0, Width: 20, Height: 20, Color: "#00000000", BorderWidths: [4]float64{1, 0, 0, 0}, BorderColor: "#0000ff"})
	top := 0*target.Stride + 10*4
	if target.Pix[top] > 100 || target.Pix[top+2] < 200 {
		t.Fatalf("top edge pixel = %d,%d,%d, want border", target.Pix[top], target.Pix[top+1], target.Pix[top+2])
	}
	inner := 10*target.Stride + 10*4
	if target.Pix[inner] != 255 || target.Pix[inner+1] != 255 || target.Pix[inner+2] != 255 {
		t.Fatalf("interior pixel = %d,%d,%d, want destination kept", target.Pix[inner], target.Pix[inner+1], target.Pix[inner+2])
	}
}

func TestDrawRectBorderRingCorner(t *testing.T) {
	target := image.NewRGBA(image.Rect(0, 0, 20, 20))
	draw.Draw(target, target.Bounds(), image.NewUniform(color.NRGBA{R: 255, G: 255, B: 255, A: 255}), image.Point{}, draw.Src)
	drawRect(target, renderCommand{Kind: "rect", X: 0, Y: 0, Width: 20, Height: 20, Color: "#ff0000", Radius: 6, BorderWidth: 1, BorderColor: "#0000ff"})
	i := 2*target.Stride + 2*4
	r, g, b := target.Pix[i], target.Pix[i+1], target.Pix[i+2]
	if r < 100 || b < 100 || g > 100 {
		t.Fatalf("corner ring pixel = %d,%d,%d, want fill/border mix without destination leak", r, g, b)
	}
}
