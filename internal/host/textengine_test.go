package host

import (
	"encoding/json"
	"slices"
	"testing"
)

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
