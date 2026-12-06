package host

import (
	"encoding/json"
	"image"
	"image/color"
	"testing"
)

func canvasTestRenderer(t *testing.T) *renderer {
	t.Helper()
	r, err := newRenderer()
	if err != nil {
		t.Fatalf("newRenderer: %v", err)
	}
	return r
}

func canvasPixel(img interface{ At(x, y int) color.Color }, x, y int) color.NRGBA {
	return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
}

func TestCanvasFillRect(t *testing.T) {
	r := canvasTestRenderer(t)
	payload := &canvasPayload{W: 10, H: 10, Ops: []canvasOp{
		{Op: "fillRect", X: 2, Y: 3, W: 4, H: 2, Color: "#ff0000", Alpha: 1, TF: [6]float64{1, 0, 0, 1, 0, 0}},
	}}
	img := r.rasterizeCanvas(payload, 1)
	if got := canvasPixel(img, 4, 4); got != (color.NRGBA{R: 255, A: 255}) {
		t.Errorf("inside pixel = %+v", got)
	}
	if got := canvasPixel(img, 1, 4); got.A != 0 {
		t.Errorf("outside pixel = %+v", got)
	}
	if got := canvasPixel(img, 4, 2); got.A != 0 {
		t.Errorf("pixel above rect = %+v", got)
	}
}

func TestCanvasClearRect(t *testing.T) {
	r := canvasTestRenderer(t)
	payload := &canvasPayload{W: 10, H: 10, Ops: []canvasOp{
		{Op: "fillRect", X: 0, Y: 0, W: 10, H: 10, Color: "#00ff00", Alpha: 1, TF: [6]float64{1, 0, 0, 1, 0, 0}},
		{Op: "clearRect", X: 2, Y: 2, W: 4, H: 4, TF: [6]float64{1, 0, 0, 1, 0, 0}},
	}}
	img := r.rasterizeCanvas(payload, 1)
	if got := canvasPixel(img, 4, 4); got.A != 0 {
		t.Errorf("cleared pixel = %+v", got)
	}
	if got := canvasPixel(img, 8, 8); got != (color.NRGBA{G: 255, A: 255}) {
		t.Errorf("kept pixel = %+v", got)
	}
}

func TestCanvasPathFill(t *testing.T) {
	r := canvasTestRenderer(t)
	// Triangle (0,0) (10,0) (0,10): (2,2) is inside, (8,8) outside.
	payload := &canvasPayload{W: 10, H: 10, Ops: []canvasOp{
		{Op: "fill", Color: "#0000ff", Alpha: 1, TF: [6]float64{1, 0, 0, 1, 0, 0}, Path: []canvasSeg{
			{T: "M", P: []float64{0, 0}},
			{T: "L", P: []float64{10, 0}},
			{T: "L", P: []float64{0, 10}},
			{T: "Z"},
		}},
	}}
	img := r.rasterizeCanvas(payload, 1)
	if got := canvasPixel(img, 2, 2); got != (color.NRGBA{B: 255, A: 255}) {
		t.Errorf("inside pixel = %+v", got)
	}
	if got := canvasPixel(img, 8, 8); got.A != 0 {
		t.Errorf("outside pixel = %+v", got)
	}
}

func TestCanvasEvenOddHole(t *testing.T) {
	r := canvasTestRenderer(t)
	payload := &canvasPayload{W: 20, H: 20, Ops: []canvasOp{
		{Op: "fill", Rule: "evenodd", Color: "#ff0000", Alpha: 1, TF: [6]float64{1, 0, 0, 1, 0, 0}, Path: []canvasSeg{
			{T: "M", P: []float64{20, 10}},
			{T: "A", P: []float64{10, 10, 10, 0, 6.283185307179586, 0}},
			{T: "M", P: []float64{15, 10}},
			{T: "A", P: []float64{10, 10, 5, 0, 6.283185307179586, 0}},
		}},
	}}
	img := r.rasterizeCanvas(payload, 1)
	if got := canvasPixel(img, 10, 10); got.A != 0 {
		t.Errorf("hole pixel = %+v", got)
	}
	if got := canvasPixel(img, 18, 10); got != (color.NRGBA{R: 255, A: 255}) {
		t.Errorf("ring pixel = %+v", got)
	}
}

func TestCanvasStroke(t *testing.T) {
	r := canvasTestRenderer(t)
	payload := &canvasPayload{W: 12, H: 12, Ops: []canvasOp{
		{Op: "stroke", Color: "#000000", Alpha: 1, LW: 2, Cap: "butt", Join: "miter", ML: 10, TF: [6]float64{1, 0, 0, 1, 0, 0}, Path: []canvasSeg{
			{T: "M", P: []float64{2, 6}},
			{T: "L", P: []float64{10, 6}},
		}},
	}}
	img := r.rasterizeCanvas(payload, 1)
	if got := canvasPixel(img, 6, 6); got != (color.NRGBA{A: 255}) {
		t.Errorf("stroke center = %+v", got)
	}
	if got := canvasPixel(img, 6, 3); got.A != 0 {
		t.Errorf("pixel outside stroke = %+v", got)
	}
}

func TestCanvasTransformAndScale(t *testing.T) {
	r := canvasTestRenderer(t)
	payload := &canvasPayload{W: 10, H: 10, Ops: []canvasOp{
		{Op: "fillRect", X: 0, Y: 0, W: 2, H: 2, Color: "#ff0000", Alpha: 1, TF: [6]float64{1, 0, 0, 1, 4, 4}},
	}}
	img := r.rasterizeCanvas(payload, 2)
	if img.Bounds().Dx() != 20 || img.Bounds().Dy() != 20 {
		t.Fatalf("bitmap size = %v", img.Bounds())
	}
	if got := canvasPixel(img, 10, 10); got != (color.NRGBA{R: 255, A: 255}) {
		t.Errorf("translated pixel at 2x = %+v", got)
	}
	if got := canvasPixel(img, 2, 2); got.A != 0 {
		t.Errorf("origin pixel = %+v", got)
	}
}

func TestCanvasAlpha(t *testing.T) {
	r := canvasTestRenderer(t)
	payload := &canvasPayload{W: 4, H: 4, Ops: []canvasOp{
		{Op: "fillRect", X: 0, Y: 0, W: 4, H: 4, Color: "#ff0000", Alpha: 0.5, TF: [6]float64{1, 0, 0, 1, 0, 0}},
	}}
	img := r.rasterizeCanvas(payload, 1)
	got := canvasPixel(img, 2, 2)
	if got.R != 255 || got.A < 120 || got.A > 135 {
		t.Errorf("half-alpha pixel = %+v", got)
	}
}

func TestCanvasColor(t *testing.T) {
	cases := map[string]color.NRGBA{
		"transparent":       {},
		"red":               {R: 255, A: 255},
		"#0f0":              {G: 255, A: 255},
		"#0000ff80":         {B: 255, A: 128},
		"rgb(10, 20, 30)":   {R: 10, G: 20, B: 30, A: 255},
		"rgba(10,20,30,.5)": {R: 10, G: 20, B: 30, A: 128},
	}
	for value, want := range cases {
		if got := canvasColor(value); got != want {
			t.Errorf("canvasColor(%q) = %+v, want %+v", value, got, want)
		}
	}
}

func TestPrepareCanvases(t *testing.T) {
	r := canvasTestRenderer(t)
	evicted := []string{}
	refreshed := []string{}
	r.evictImage = func(src string) { evicted = append(evicted, src) }
	r.refreshImage = func(src string, _ image.Rectangle) { refreshed = append(refreshed, src) }
	payload := func(version int) string {
		encoded, _ := json.Marshal(canvasPayload{W: 4, H: 4, V: version, Ops: []canvasOp{
			{Op: "fillRect", X: 0, Y: 0, W: 4, H: 4, Color: "#ff0000", Alpha: 1, TF: [6]float64{1, 0, 0, 1, 0, 0}},
		}})
		return string(encoded)
	}
	commands := []renderCommand{{Kind: "canvas", Owner: 7, Canvas: payload(1)}}
	r.prepareCanvases(commands)
	if commands[0].Kind != "image" || commands[0].Src != "canvas:7" {
		t.Fatalf("command = %+v", commands[0])
	}
	if _, ok := cachedImage("canvas:7"); !ok {
		t.Fatal("canvas bitmap not cached")
	}

	commands = []renderCommand{{Kind: "canvas", Owner: 7, Canvas: payload(1)}}
	r.prepareCanvases(commands)
	if len(evicted) != 0 || len(refreshed) != 0 {
		t.Fatalf("same version evicted %v refreshed %v", evicted, refreshed)
	}

	commands[0] = renderCommand{Kind: "canvas", Owner: 7, Canvas: payload(2)}
	r.prepareCanvases(commands)
	if commands[0].Src != "canvas:7" {
		t.Fatalf("command = %+v", commands[0])
	}
	if len(refreshed) != 1 || refreshed[0] != "canvas:7" {
		t.Errorf("refreshed = %v", refreshed)
	}
	if len(evicted) != 0 {
		t.Errorf("evicted = %v", evicted)
	}

	r.prepareCanvases(nil)
	if _, ok := cachedImage("canvas:7"); ok {
		t.Error("removed node's canvas still cached")
	}
	if len(r.canvasKeys) != 0 {
		t.Errorf("canvasKeys = %v", r.canvasKeys)
	}
	if len(evicted) != 1 || evicted[0] != "canvas:7" {
		t.Errorf("evicted = %v", evicted)
	}
}

func TestCanvasOpsBounds(t *testing.T) {
	payload := &canvasPayload{W: 100, H: 100, Ops: []canvasOp{
		{Op: "fillRect", X: 10, Y: 20, W: 5, H: 5, TF: [6]float64{1, 0, 0, 1, 0, 0}},
		{Op: "stroke", LW: 2, TF: [6]float64{1, 0, 0, 1, 0, 0}, Path: []canvasSeg{
			{T: "M", P: []float64{50, 50}},
			{T: "L", P: []float64{60, 50}},
		}},
	}}
	bounds := canvasOpsBounds(payload, 2)
	if !image.Rect(20, 40, 31, 51).In(bounds) {
		t.Errorf("bounds %v miss the fillRect at 2x", bounds)
	}
	if !image.Rect(100, 100, 121, 101).In(bounds) {
		t.Errorf("bounds %v miss the stroke at 2x", bounds)
	}
	if bounds.Min.X != 20 || bounds.Max.X > 142 {
		t.Errorf("bounds %v wider than the ops", bounds)
	}
}

func TestCanvasFillText(t *testing.T) {
	r := canvasTestRenderer(t)
	payload := &canvasPayload{W: 60, H: 20, Ops: []canvasOp{
		{Op: "fillText", Text: "Ag", X: 2, Y: 14, Color: "#000000", Alpha: 1, FS: 13, FW: 400, TF: [6]float64{1, 0, 0, 1, 0, 0}},
	}}
	img := r.rasterizeCanvas(payload, 1)
	ink := 0
	for y := 0; y < 20; y++ {
		for x := 0; x < 60; x++ {
			if canvasPixel(img, x, y).A > 0 {
				ink++
			}
		}
	}
	if ink == 0 {
		t.Error("fillText painted nothing")
	}
}
