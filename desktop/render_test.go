package main

import (
	"encoding/json"
	"image/color"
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
		{name: "unsupported length", value: "#11223344", want: color.NRGBA{A: 255}},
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
		{name: "goja integer", value: int64(600), want: 600},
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
	renderer, err := newRenderer()
	if err != nil {
		t.Fatalf("newRenderer: %v", err)
	}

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
