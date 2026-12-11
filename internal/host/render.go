package host

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strconv"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/r1cardohj/vuedraw/internal/text"
)

type size struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type renderFrame struct {
	Viewport size            `json:"viewport"`
	Commands []renderCommand `json:"commands"`
	Caret    *caretInfo      `json:"caret"`
}

type caretInfo struct {
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Height   float64 `json:"height"`
	FontSize float64 `json:"fontSize"`
}

type renderCommand struct {
	Kind                string     `json:"kind"`
	Owner               int        `json:"owner"`
	Src                 string     `json:"src"`
	Canvas              string     `json:"canvas"`
	HoverSpan           int        `json:"hoverSpan"`
	X                   float64    `json:"x"`
	Y                   float64    `json:"y"`
	Width               float64    `json:"width"`
	Height              float64    `json:"height"`
	Color               string     `json:"color"`
	Radius              float64    `json:"radius"`
	Radii               [4]float64 `json:"radii"`
	BorderWidth         float64    `json:"borderWidth"`
	BorderColor         string     `json:"borderColor"`
	BorderWidths        [4]float64 `json:"borderWidths"`
	Shadow              [4]float64 `json:"shadow"`
	Text                string     `json:"text"`
	Spans               string     `json:"spans"`
	FontSize            float64    `json:"fontSize"`
	FontWeight          any        `json:"fontWeight"`
	LineHeight          float64    `json:"lineHeight"`
	Opaque              bool       `json:"opaque"`
	Background          string     `json:"background"`
	SelectionBackground string     `json:"selectionBackground"`
	SelStart            int        `json:"selStart"`
	SelEnd              int        `json:"selEnd"`
	Clip                *clipRect  `json:"clip"`
}

type clipRect struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type frameBuffer struct {
	Width  int
	Height int
	Pixels []byte
}

type renderer struct {
	viewport        size
	frame           renderFrame
	regular         *opentype.Font
	semiBold        *opentype.Font
	regularFaces    map[int]font.Face
	semiBoldFaces   map[int]font.Face
	fallbackRegular []*opentype.Font
	fallbackBold    []*opentype.Font
	fallbackFaces   map[*opentype.Font]map[int]font.Face
	fallbacksLoaded bool
	primaryTried    bool
	fallbackData    [][]byte
	measurements    map[measurementKey]size
	native          *text.System
	repaint         func()
	scale           float64
	evictImage      func(string)
	refreshImage    func(string, image.Rectangle)
	canvasKeys      map[int]int
	canvasParsed    map[int]*canvasPayload
	canvasSource    map[int]string
	canvasGPU       bool
	// presentCanvasOps leaves kind "canvas" (+ payload) for the browser
	// presenter to replay, instead of rasterizing to a host image cache.
	presentCanvasOps bool
	scratch          canvasScratch
	canvasMask       []byte
}

type measurementKey struct {
	content    string
	fontSize   float64
	weight     float64
	lineHeight float64
}

func newRenderer() (*renderer, error) {
	r := &renderer{
		viewport:      size{Width: 800, Height: 600},
		regularFaces:  make(map[int]font.Face),
		semiBoldFaces: make(map[int]font.Face),
		fallbackFaces: make(map[*opentype.Font]map[int]font.Face),
		measurements:  make(map[measurementKey]size),
		scale:         1,
		canvasKeys:    make(map[int]int),
		canvasParsed:  make(map[int]*canvasPayload),
		canvasSource:  make(map[int]string),
	}
	r.initNativeText()
	// The embedded Inter faces are the software fallback for platforms without
	// a text engine; desktop builds leave them out (see render_fonts_*.go).
	if regularFont != nil {
		regular, err := opentype.Parse(regularFont)
		if err != nil {
			return nil, fmt.Errorf("parse regular font: %w", err)
		}
		semiBold, err := opentype.Parse(semiBoldFont)
		if err != nil {
			return nil, fmt.Errorf("parse semibold font: %w", err)
		}
		r.regular = regular
		r.semiBold = semiBold
	}
	if r.native == nil && r.regular == nil {
		r.ensurePrimary()
	}
	if r.native == nil && r.regular == nil {
		return nil, fmt.Errorf("text rendering is unavailable: no platform text engine and no fallback font (build with -tags vuedraw_fontfallback)")
	}
	return r, nil
}

func fontWeightValue(value any) float64 {
	switch value := value.(type) {
	case float64:
		return value
	case int:
		return float64(value)
	case int64:
		return float64(value)
	case string:
		parsed, _ := strconv.ParseFloat(value, 64)
		return parsed
	default:
		return 400
	}
}

func (r *renderer) face(fontSize float64, weight any) font.Face {
	r.ensurePrimary()
	if r.regular == nil {
		return nil
	}
	key := int(math.Round(fontSize * 64))
	semiBold := fontWeightValue(weight) >= 600 && r.semiBold != nil
	faces := r.regularFaces
	source := r.regular
	if semiBold {
		faces = r.semiBoldFaces
		source = r.semiBold
	}
	if face, ok := faces[key]; ok {
		return face
	}
	face, err := opentype.NewFace(source, &opentype.FaceOptions{
		Size:    fontSize,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		panic(err)
	}
	faces[key] = face
	return face
}

func (r *renderer) measureSize(content string, fontSize float64, weight any, lineHeight float64) size {
	key := measurementKey{content: content, fontSize: fontSize, weight: fontWeightValue(weight), lineHeight: lineHeight}
	if cached, ok := r.measurements[key]; ok {
		return cached
	}
	if r.native != nil {
		measured := r.measureSizeNative(content, fontSize, weight, lineHeight)
		if len(r.measurements) >= 8192 {
			clear(r.measurements)
		}
		r.measurements[key] = measured
		return measured
	}
	runs := r.textRuns(content, fontSize, weight)
	width, ascent, descent := measureRuns(runs)
	if len(runs) == 0 {
		if face := r.face(fontSize, weight); face != nil {
			metrics := face.Metrics()
			ascent, descent = metrics.Ascent, metrics.Descent
		}
	}
	height := float64(ascent+descent) / 64
	if lineHeight > 0 {
		height = fontSize * lineHeight
	} else if height < fontSize*1.2 {
		height = fontSize * 1.2
	}
	measured := size{Width: float64(width) / 64, Height: height}
	if len(r.measurements) >= 8192 {
		clear(r.measurements)
	}
	r.measurements[key] = measured
	return measured
}

func (r *renderer) measureText(content string, fontSize float64, weight any) string {
	encoded, _ := json.Marshal(r.measureSize(content, fontSize, weight, 0))
	return string(encoded)
}

func (r *renderer) rasterize() frameBuffer {
	width := max(1, int(math.Ceil(r.viewport.Width)))
	height := max(1, int(math.Ceil(r.viewport.Height)))
	if r.native != nil {
		r.native.BeginFrame()
	}
	target := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(target, target.Bounds(), image.NewUniform(color.NRGBA{R: 243, G: 244, B: 246, A: 255}), image.Point{}, draw.Src)

	for _, command := range r.frame.Commands {
		switch command.Kind {
		case "rect":
			drawRect(target, command)
		case "text":
			r.drawText(target, command)
		case "image":
			drawImage(target, command)
		case "canvas":
			payload := r.canvasPayload(command.Owner, command.Canvas)
			src := ""
			if payload != nil {
				src = r.rasterizeCanvasCommand(command.Owner, payload)
			}
			if src != "" {
				image := command
				image.Kind = "image"
				image.Src = src
				drawImage(target, image)
			}
		}
	}
	if r.native != nil && r.native.Full() {
		r.native.MakeRoom()
	}

	pixels := make([]byte, len(target.Pix))
	for index := 0; index < len(target.Pix); index += 4 {
		pixels[index] = target.Pix[index+2]
		pixels[index+1] = target.Pix[index+1]
		pixels[index+2] = target.Pix[index]
		pixels[index+3] = 255
	}
	return frameBuffer{Width: width, Height: height, Pixels: pixels}
}

func clipBounds(target *image.RGBA, clip *clipRect) image.Rectangle {
	if clip == nil {
		return target.Bounds()
	}
	return image.Rect(
		int(clip.X),
		int(clip.Y),
		int(math.Ceil(clip.X+clip.Width)),
		int(math.Ceil(clip.Y+clip.Height)),
	).Intersect(target.Bounds())
}

func drawRoundedRect(target *image.RGBA, command renderCommand, bounds image.Rectangle, clr color.NRGBA, radii [4]float64) {
	centerX := command.X + command.Width/2
	centerY := command.Y + command.Height/2
	limit := math.Min(command.Width, command.Height) / 2
	fullLeft := min(bounds.Max.X, max(bounds.Min.X, int(math.Ceil(command.X))))
	fullRight := min(bounds.Max.X, max(bounds.Min.X, int(math.Floor(command.X+command.Width))))
	fullTop := int(math.Ceil(command.Y))
	fullBottom := int(math.Floor(command.Y + command.Height))
	paintRow := func(y int) {
		dy := float64(y) + 0.5 - centerY
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			dx := float64(x) + 0.5 - centerX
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
				blendPixel(target, x, y, clr, alpha)
			}
		}
	}
	runStart := -1
	flushRun := func(end int) {
		if runStart >= 0 && runStart < end && fullLeft < fullRight {
			draw.Draw(target, image.Rect(fullLeft, runStart, fullRight, end), image.NewUniform(clr), image.Point{}, draw.Over)
		}
		runStart = -1
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		if y < fullTop || y >= fullBottom {
			flushRun(y)
			paintRow(y)
			continue
		}
		dy := float64(y) + 0.5 - centerY
		leftRadius := radii[2]
		rightRadius := radii[3]
		if dy < 0 {
			leftRadius = radii[0]
			rightRadius = radii[1]
		}
		leftRadius = math.Min(leftRadius, limit)
		rightRadius = math.Min(rightRadius, limit)
		fillStart := fullLeft
		fillEnd := fullRight
		if leftRadius > 0 && math.Abs(dy) > command.Height/2-leftRadius {
			fillStart = min(fullRight, max(fullLeft, int(math.Ceil(command.X+leftRadius))))
		}
		if rightRadius > 0 && math.Abs(dy) > command.Height/2-rightRadius {
			fillEnd = min(fullRight, max(fullLeft, int(math.Floor(command.X+command.Width-rightRadius))))
		}
		if fillStart > fillEnd {
			flushRun(y)
			paintRow(y)
			continue
		}
		if fillStart == fullLeft && fillEnd == fullRight {
			if runStart < 0 {
				runStart = y
			}
		} else {
			flushRun(y)
			if fillStart < fillEnd {
				draw.Draw(target, image.Rect(fillStart, y, fillEnd, y+1), image.NewUniform(clr), image.Point{}, draw.Over)
			}
		}
		for x := bounds.Min.X; x < fillStart; x++ {
			dx := float64(x) + 0.5 - centerX
			if alpha := coverage(dx, dy, command.Width/2, command.Height/2, leftRadius); alpha > 0 {
				blendPixel(target, x, y, clr, alpha)
			}
		}
		for x := fillEnd; x < bounds.Max.X; x++ {
			dx := float64(x) + 0.5 - centerX
			if alpha := coverage(dx, dy, command.Width/2, command.Height/2, rightRadius); alpha > 0 {
				blendPixel(target, x, y, clr, alpha)
			}
		}
	}
	flushRun(bounds.Max.Y)
}

func drawRect(target *image.RGBA, command renderCommand) {
	bounds := image.Rect(
		int(command.X),
		int(command.Y),
		int(math.Ceil(command.X+command.Width)),
		int(math.Ceil(command.Y+command.Height)),
	).Intersect(clipBounds(target, command.Clip))
	if bounds.Empty() {
		return
	}
	clr := parseColor(command.Color)
	radii := command.Radii
	if radii == ([4]float64{}) {
		radii = [4]float64{command.Radius, command.Radius, command.Radius, command.Radius}
	}
	widths := command.BorderWidths
	if widths == ([4]float64{}) && command.BorderWidth > 0 {
		widths = [4]float64{command.BorderWidth, command.BorderWidth, command.BorderWidth, command.BorderWidth}
	}
	hasBorder := (widths[0] > 0 || widths[1] > 0 || widths[2] > 0 || widths[3] > 0) && command.BorderColor != ""
	if radii[0] <= 0 && radii[1] <= 0 && radii[2] <= 0 && radii[3] <= 0 && !hasBorder {
		draw.Draw(target, bounds, image.NewUniform(clr), image.Point{}, draw.Over)
		return
	}
	if !hasBorder && radii[0] >= 0 && radii[1] >= 0 && radii[2] >= 0 && radii[3] >= 0 {
		drawRoundedRect(target, command, bounds, clr, radii)
		return
	}

	centerX := command.X + command.Width/2
	centerY := command.Y + command.Height/2
	limit := math.Min(command.Width, command.Height) / 2
	border := parseColor(command.BorderColor)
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
			alpha := coverage(dx, dy, command.Width/2, command.Height/2, radius)
			if hasBorder {
				innerRadius := math.Max(0, radius-max(widths[0], widths[3]))
				if dx >= 0 {
					innerRadius = math.Max(0, radius-max(widths[0], widths[1]))
				}
				if dy >= 0 {
					if dx >= 0 {
						innerRadius = math.Max(0, radius-max(widths[2], widths[1]))
					} else {
						innerRadius = math.Max(0, radius-max(widths[2], widths[3]))
					}
				}
				inner := coverage(dx-(widths[3]-widths[1])/2, dy-(widths[0]-widths[2])/2, command.Width/2-(widths[3]+widths[1])/2, command.Height/2-(widths[0]+widths[2])/2, innerRadius)
				ring := max(0, alpha-inner)
				if alpha > 0 {
					blendBorderPixel(target, x, y, clr, border, inner, ring)
				}
				continue
			}
			if alpha > 0 {
				blendPixel(target, x, y, clr, alpha)
			}
		}
	}
}

// coverage is the rounded-rect signed-distance coverage of a pixel offset
// (dx, dy) from the rect center, with the given half extents and corner
// radius: 1 inside, 0 outside, antialiased across half a pixel.
func coverage(dx, dy, halfWidth, halfHeight, radius float64) float64 {
	qx := math.Abs(dx) - (halfWidth - radius)
	qy := math.Abs(dy) - (halfHeight - radius)
	distance := math.Hypot(max(qx, 0), max(qy, 0)) + min(max(qx, qy), 0) - radius
	return max(0, min(1, 0.5-distance))
}

// blendBorderPixel composites fill and border ring in one pass so the
// destination never leaks through between their antialiased edges.
func blendBorderPixel(target *image.RGBA, x, y int, fill, border color.NRGBA, inner, ring float64) {
	i := y*target.Stride + x*4
	fa, ba := float64(fill.A)/255*inner, float64(border.A)/255*ring
	keep := 1 - fa - ba
	for c := range 3 {
		var src float64
		switch c {
		case 0:
			src = float64(fill.R)/255*fa + float64(border.R)/255*ba
		case 1:
			src = float64(fill.G)/255*fa + float64(border.G)/255*ba
		case 2:
			src = float64(fill.B)/255*fa + float64(border.B)/255*ba
		}
		target.Pix[i+c] = uint8(min(255, src*255+float64(target.Pix[i+c])*keep))
	}
	target.Pix[i+3] = uint8(min(255, (fa+ba)*255+float64(target.Pix[i+3])*keep))
}

func blendPixel(target *image.RGBA, x, y int, source color.NRGBA, alpha float64) {
	source.A = uint8(float64(source.A) * alpha)
	draw.Draw(target, image.Rect(x, y, x+1, y+1), image.NewUniform(source), image.Point{}, draw.Over)
}

func (r *renderer) drawText(target *image.RGBA, command renderCommand) {
	if r.native != nil {
		r.drawTextNative(target, command)
		return
	}
	runs := r.textRuns(command.Text, command.FontSize, command.FontWeight)
	dot := fixed.Point26_6{
		X: fixed.Int26_6(math.Round(command.X * 64)),
		Y: fixed.Int26_6(math.Round(command.Y * 64)),
	}
	dst := target
	if command.Clip != nil {
		if sub, ok := target.SubImage(clipBounds(target, command.Clip)).(*image.RGBA); ok {
			dst = sub
		}
	}
	drawRuns(dst, image.NewUniform(parseColor(command.Color)), runs, dot)
}

func parseColor(value string) color.NRGBA {
	if len(value) > 0 && value[0] == '#' {
		value = value[1:]
	}
	if len(value) == 3 {
		value = string([]byte{value[0], value[0], value[1], value[1], value[2], value[2]})
	}
	if len(value) == 4 {
		value = string([]byte{value[0], value[0], value[1], value[1], value[2], value[2], value[3], value[3]})
	}
	if len(value) != 6 && len(value) != 8 {
		return color.NRGBA{A: 255}
	}
	number, err := strconv.ParseUint(value, 16, 32)
	if err != nil {
		return color.NRGBA{A: 255}
	}
	alpha := uint8(255)
	if len(value) == 8 {
		alpha = uint8(number)
		number >>= 8
	}
	return color.NRGBA{R: uint8(number >> 16), G: uint8(number >> 8), B: uint8(number), A: alpha}
}
