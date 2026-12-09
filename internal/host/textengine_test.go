package host

import (
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"slices"
	"testing"

	"github.com/r1cardohj/vuedraw/internal/text"
)

func TestTextLineVisible(t *testing.T) {
	line := &text.Line{Y: 20, Height: 20}
	for _, test := range []struct {
		name        string
		top, bottom float64
		want        bool
	}{
		{name: "inside", top: 0, bottom: 600, want: true},
		{name: "above", top: 0, bottom: 120, want: false},
		{name: "below", top: 140, bottom: 200, want: false},
		{name: "overlap above", top: 0, bottom: 121, want: true},
		{name: "overlap below", top: 139, bottom: 200, want: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := textLineVisible(line, 100, test.top, test.bottom); got != test.want {
				t.Fatalf("textLineVisible() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestGraphemeBoundaries(t *testing.T) {
	tests := []struct {
		value string
		want  []int
	}{
		{value: "", want: []int{0}},
		{value: "A😀B", want: []int{0, 1, 3, 4}},
		{value: "A👨‍👩‍👧B", want: []int{0, 1, 9, 10}},
		{value: "🇨🇳!", want: []int{0, 4, 5}},
		{value: "👍🏽", want: []int{0, 4}},
	}
	for _, test := range tests {
		if got := graphemeBoundaries(test.value); !slices.Equal(got, test.want) {
			t.Fatalf("graphemeBoundaries(%q) = %v, want %v", test.value, got, test.want)
		}
	}
}

func TestNativeMeasureEmoji(t *testing.T) {
	renderer, err := newRenderer()
	if err != nil {
		t.Fatalf("newRenderer: %v", err)
	}
	if renderer.native == nil {
		t.Skip("no native text engine available")
	}

	var plain, emoji size
	json.Unmarshal([]byte(renderer.measureText("Hi", 16, 400)), &plain)
	json.Unmarshal([]byte(renderer.measureText("Hi 👋", 16, 400)), &emoji)
	if plain.Width <= 0 || emoji.Width <= plain.Width {
		t.Fatalf("emoji width %v should exceed plain width %v", emoji.Width, plain.Width)
	}
	if emoji.Height < 16*1.2 {
		t.Fatalf("emoji height %v below line floor", emoji.Height)
	}
}

func TestNativeWeightWidths(t *testing.T) {
	renderer, err := newRenderer()
	if err != nil {
		t.Fatalf("newRenderer: %v", err)
	}
	if renderer.native == nil {
		t.Skip("no native text engine available")
	}

	var regular, bold size
	json.Unmarshal([]byte(renderer.measureText("Hello world", 16, 400)), &regular)
	json.Unmarshal([]byte(renderer.measureText("Hello world", 16, 600)), &bold)
	if bold.Width <= regular.Width {
		t.Fatalf("semibold width %v should exceed regular width %v", bold.Width, regular.Width)
	}
}

func TestNativeRasterizeColorEmoji(t *testing.T) {
	renderer, err := newRenderer()
	if err != nil {
		t.Fatalf("newRenderer: %v", err)
	}
	if renderer.native == nil {
		t.Skip("no native text engine available")
	}
	renderer.viewport = size{Width: 80, Height: 48}
	renderer.frame = renderFrame{Commands: []renderCommand{
		{Kind: "text", X: 10, Y: 34, Text: "👋", FontSize: 28, FontWeight: 400, Color: "#111827"},
	}}

	buffer := renderer.rasterize()
	chromatic := 0
	for index := 0; index < len(buffer.Pixels); index += 4 {
		r, g, b := buffer.Pixels[index], buffer.Pixels[index+1], buffer.Pixels[index+2]
		hi, lo := max(r, g, b), min(r, g, b)
		if hi-lo > 30 {
			chromatic++
		}
	}
	if chromatic < 20 {
		t.Fatalf("color emoji produced %d chromatic pixels, want a colored glyph", chromatic)
	}
}

func TestNativeRasterizeTextInk(t *testing.T) {
	renderer, err := newRenderer()
	if err != nil {
		t.Fatalf("newRenderer: %v", err)
	}
	if renderer.native == nil {
		t.Skip("no native text engine available")
	}
	renderer.viewport = size{Width: 120, Height: 40}
	renderer.frame = renderFrame{Commands: []renderCommand{
		{Kind: "text", X: 10, Y: 30, Text: "Hi 你好", FontSize: 20, FontWeight: 400, Color: "#111827"},
	}}

	buffer := renderer.rasterize()
	ink := 0
	for index := 0; index < len(buffer.Pixels); index += 4 {
		if buffer.Pixels[index] < 200 && buffer.Pixels[index+1] < 200 {
			ink++
		}
	}
	if ink < 30 {
		t.Fatalf("text produced %d ink pixels, want visible glyphs", ink)
	}
}

func TestNativeRasterizeEmojiInputLike(t *testing.T) {
	for _, clip := range []*clipRect{nil, {X: 10, Y: 10, Width: 200, Height: 40}} {
		renderer, err := newRenderer()
		if err != nil {
			t.Fatalf("newRenderer: %v", err)
		}
		if renderer.native == nil {
			t.Skip("no native text engine available")
		}
		renderer.viewport = size{Width: 240, Height: 60}
		renderer.frame = renderFrame{Commands: []renderCommand{
			{Kind: "text", X: 12, Y: 36, Text: "😂", FontSize: 16, FontWeight: 400, Color: "#111827", Clip: clip},
		}}
		buffer := renderer.rasterize()
		chromatic := 0
		for index := 0; index < len(buffer.Pixels); index += 4 {
			r, g, b := buffer.Pixels[index], buffer.Pixels[index+1], buffer.Pixels[index+2]
			if max(r, g, b)-min(r, g, b) > 30 {
				chromatic++
			}
		}
		t.Logf("clip=%v chromatic=%d", clip, chromatic)
		if chromatic < 10 {
			t.Fatalf("clip=%v: emoji produced %d chromatic pixels", clip, chromatic)
		}
	}
}

func TestNativeMeasureKeepsTrailingSpaces(t *testing.T) {
	renderer, err := newRenderer()
	if err != nil {
		t.Fatalf("newRenderer: %v", err)
	}
	if renderer.native == nil {
		t.Skip("no native text engine available")
	}
	var space, a, aSpace size
	json.Unmarshal([]byte(renderer.measureText(" ", 16, 400)), &space)
	json.Unmarshal([]byte(renderer.measureText("a", 16, 400)), &a)
	json.Unmarshal([]byte(renderer.measureText("a ", 16, 400)), &aSpace)
	if space.Width <= 0 {
		t.Fatalf("space width %v, want a positive advance for the caret", space.Width)
	}
	if aSpace.Width <= a.Width {
		t.Fatalf("trailing space width %v should exceed %v", aSpace.Width, a.Width)
	}
}

func TestNativeSpanColor(t *testing.T) {
	renderer, err := newRenderer()
	if err != nil {
		t.Fatalf("newRenderer: %v", err)
	}
	target := image.NewRGBA(image.Rect(0, 0, 300, 60))
	draw.Draw(target, target.Bounds(), image.NewUniform(color.NRGBA{R: 255, G: 255, B: 255, A: 255}), image.Point{}, draw.Src)
	renderer.drawTextNative(target, renderCommand{
		Kind: "text", X: 10, Y: 30, Text: "Stream app",
		Color: "#111827", FontSize: 16, FontWeight: 400,
		Spans: `[{"end":6,"family":"monospace","color":"#8250df"},{"end":10,"family":"monospace"}]`,
	})
	purple, dark := 0, 0
	for y := 0; y < 60; y++ {
		for x := 0; x < 300; x++ {
			i := y*target.Stride + x*4
			r, g, b := target.Pix[i], target.Pix[i+1], target.Pix[i+2]
			if b > 150 && r > 60 && g < r {
				purple++
			}
			if r < 100 && g < 100 && b < 100 {
				dark++
			}
		}
	}
	if purple == 0 || dark == 0 {
		t.Fatalf("span colors not drawn: purple=%d dark=%d", purple, dark)
	}
}

func TestNativeSpanBackground(t *testing.T) {
	renderer, err := newRenderer()
	if err != nil {
		t.Fatalf("newRenderer: %v", err)
	}
	if renderer.native == nil {
		t.Skip("no native text engine available")
	}
	const spansJSON = `[{"end":5},{"end":9,"family":"monospace","background":"#eff0f1","backgroundRadius":6,"paddingX":4},{"end":14}]`
	spans := text.DecodeSpans(spansFromJSON(spansJSON))
	layout := renderer.native.Layout(text.Params{Text: "some code rest", Style: textStyle(16, 400, 0), KeepSpaces: true, Spans: spansFromJSON(spansJSON)})
	if len(layout.Lines) != 1 {
		t.Fatalf("lines = %d, want 1", len(layout.Lines))
	}
	line := &layout.Lines[0]
	boxes := line.SpanBoxes(spans)
	if len(boxes) != 1 || boxes[0].Span != 1 {
		t.Fatalf("boxes = %v, want one for span 1", boxes)
	}
	first, last := -1, -1
	for i, g := range line.Glyphs {
		if g.Cluster >= 5 && g.Cluster < 9 {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	if first < 0 {
		t.Fatal("code glyphs missing")
	}
	left := line.Glyphs[first].X - 4
	right := line.Glyphs[last].X + line.Glyphs[last].Advance + 4
	if boxes[0].X < left-0.5 || boxes[0].X+boxes[0].Width > right+0.5 {
		t.Fatalf("box [%v,%v] does not pad the code run [%v,%v]", boxes[0].X, boxes[0].X+boxes[0].Width, left, right)
	}
	target := image.NewRGBA(image.Rect(0, 0, 300, 60))
	draw.Draw(target, target.Bounds(), image.NewUniform(color.NRGBA{R: 255, G: 255, B: 255, A: 255}), image.Point{}, draw.Src)
	renderer.drawTextNative(target, renderCommand{
		Kind: "text", X: 10, Y: 30, Text: "some code rest",
		Color: "#111827", FontSize: 16, FontWeight: 400, Spans: spansJSON,
	})
	shade, minX, maxX := 0, 300, 0
	for y := 0; y < 60; y++ {
		for x := 0; x < 300; x++ {
			i := y*target.Stride + x*4
			r, g, b := target.Pix[i], target.Pix[i+1], target.Pix[i+2]
			if r > 225 && r < 250 && g > 225 && g < 250 && b > 225 && b < 250 && b >= r {
				shade++
				minX = min(minX, x)
				maxX = max(maxX, x)
			}
		}
	}
	if shade == 0 {
		t.Fatal("span background not drawn")
	}
	if float64(minX) > 10+float64(left)+1 || float64(maxX) < 10+float64(right)-1 {
		t.Fatalf("background pixels [%d,%d] do not cover the padded box [%v,%v]", minX, maxX, 10+left, 10+right)
	}
}
