package host

import (
	"encoding/json"
	"image"
	"image/color"
	"math"

	"github.com/r1cardohj/vuedraw/internal/scene"
	"github.com/r1cardohj/vuedraw/internal/text"
)

func (r *renderer) initNativeText() {
	sys := text.New()
	if probe := sys.Layout(text.Params{Text: "A", Style: textStyle(16, 400, 0)}); probe.Width <= 0 {
			return
	}
	r.native = sys
}

func textStyle(fontSize float64, weight any, lineHeight float64) text.Style {
	return text.Style{
		Family:     "system-ui",
		Size:       float32(fontSize),
		Weight:     int(fontWeightValue(weight)),
		LineHeight: float32(lineHeight),
	}
}

// graphemeBoundaries returns the UTF-16 offsets of grapheme cluster starts
// and the end of value, as text.Boundaries finds them.
func graphemeBoundaries(value string) []int {
	runes := []rune(value)
	var b text.Boundaries
	b.Reset(runes)
	offsets := b.GraphemeOffsets()
	units := make([]int, len(offsets))
u := 0
	ri := 0
	for k, offset := range offsets {
		for ri < offset {
			if runes[ri] > 0xffff {
				u += 2
			} else {
				u++
			}
			ri++
		}
		units[k] = u
	}
	return units
}

func (r *renderer) nativeLayout(content string, width float64, fontSize float64, weight any, spans string, lineHeight float64) *text.Layout {
	if r.native == nil {
		return &text.Layout{}
	}
	return r.native.Layout(text.Params{Text: content, Style: textStyle(fontSize, weight, lineHeight), Width: float32(width), KeepSpaces: true, Spans: spansFromJSON(spans)})
}

type textareaNavigation struct {
	Cursor int     `json:"cursor"`
	GoalX  float64 `json:"goalX"`
}

func (r *renderer) textareaNavigate(value string, cursor int, action string, goalX float64, width float64, fontSize float64, weight any, lineHeight float64) string {
	result := textareaNavigation{Cursor: cursor, GoalX: -1}
	layout := r.nativeLayout(value, width, fontSize, weight, "", lineHeight)
	ri := utf16ToRuneIndex(value, cursor)
	switch action {
	case "up", "down":
		if len(layout.Lines) == 0 {
			break
		}
		li := layout.LineAt(ri)
		x, _, _ := layout.Caret(ri)
		if goalX >= 0 {
			x = float32(goalX)
		} else {
			goalX = float64(x)
		}
		result.GoalX = goalX
		target := li - 1
		if action == "down" {
			target = li + 1
		}
		if target < 0 || target >= len(layout.Lines) {
			break
		}
		line := &layout.Lines[target]
		result.Cursor = runeToUTF16Index(value, layout.IndexAt(x, line.Y+line.Height/2))
	case "lineStart", "lineEnd":
		if len(layout.Lines) > 0 {
			line := &layout.Lines[layout.LineAt(ri)]
			index := line.Start
			if action == "lineEnd" {
				index = line.End
			}
			result.Cursor = runeToUTF16Index(value, index)
		}
	case "docStart":
		result.Cursor = 0
	case "docEnd":
		result.Cursor = runeToUTF16Index(value, len([]rune(value)))
	}
	encoded, _ := json.Marshal(result)
	return string(encoded)
}

func utf16ToRuneIndex(value string, units int) int {
	if units <= 0 {
		return 0
	}
	u, ri := 0, 0
	for _, char := range value {
		if u >= units {
			return ri
		}
		if char > 0xffff {
			u += 2
		} else {
			u++
		}
		ri++
	}
	return ri
}

func runeToUTF16Index(value string, runeIndex int) int {
	u, ri := 0, 0
	for _, char := range value {
		if ri >= runeIndex {
			break
		}
		if char > 0xffff {
			u += 2
		} else {
			u++
		}
		ri++
	}
	return u
}

func (r *renderer) measureSizeNative(content string, fontSize float64, weight any, lineHeight float64) size {
	layout := r.native.Layout(text.Params{Text: content, Style: textStyle(fontSize, weight, lineHeight), KeepSpaces: true})
	height := float64(layout.Height)
	if lineHeight == 0 && height < fontSize*1.2 {
		height = fontSize * 1.2
	}
	return size{Width: float64(layout.Width), Height: height}
}

func (r *renderer) drawTextNative(target *image.RGBA, command renderCommand) {
	for pass := 0; pass < 2; pass++ {
		r.drawTextNativePass(target, command)
		if r.native == nil || !r.native.Full() {
			return
		}
		r.native.MakeRoom()
	}
}

func textLineVisible(line *text.Line, offsetY, top, bottom float64) bool {
	lineTop := offsetY + float64(line.Y)
	lineBottom := lineTop + float64(line.Height)
	return lineBottom > top && lineTop < bottom
}

func (r *renderer) drawTextNativePass(target *image.RGBA, command renderCommand) {
	params := text.Params{Text: command.Text, Style: textStyle(command.FontSize, command.FontWeight, command.LineHeight), KeepSpaces: true}
	if command.Width > 0 {
		params.Width = float32(command.Width)
	}
	params.Spans = spansFromJSON(command.Spans)
	layout := r.native.Layout(params)
	if len(layout.Lines) == 0 {
		return
	}
	clr := parseColor(command.Color)
	spans := text.DecodeSpans(params.Spans)
	js := jsonSpansOf(command.Spans)
	bounds := clipBounds(target, command.Clip)
	tp := r.native.TextParams()
	offsetY := command.Y - float64(layout.Lines[0].Baseline)
	for i := range layout.Lines {
		line := &layout.Lines[i]
		if !textLineVisible(line, offsetY, float64(bounds.Min.Y), float64(bounds.Max.Y)) {
			continue
		}
		for _, box := range spanBoxCommands(command, line, spans, offsetY) {
			drawRect(target, box)
		}
		baseline := float32(r.native.Baseline(float32(offsetY + float64(line.Baseline))))
		for _, g := range line.Glyphs {
			if g.Object {
				continue
			}
			pen := command.X + float64(g.X)
			gclr := clr
			if s := spanColor(spans, g); s != "" {
				gclr = parseColor(s)
			}
			gi := r.native.Glyph(g.Font, g.ID, 1, float32(pen), text.ShadeOf(gclr.R, gclr.G, gclr.B), command.Opaque, true)
			if !gi.OK {
				continue
			}
			x := int(math.Floor(pen)) + int(gi.Left)
			y := int(baseline) + int(gi.Top)
			boost := float32(0)
			if gi.Thin {
				boost = 0.5
			}
			blitGlyph(target, bounds, r.native.MaskAtlas, r.native.ColorAtlas, gi, x, y, gclr, parseColor(glyphBackground(command, g, spans)), tp.Contrast, tp.SubpixelContrast, boost, tp.GammaRatios)
		}
		// Decorations after glyphs so strikethrough (and solid underlines
		// through descenders) stay visible over ink.
		for _, u := range r.underlineStrokes(command, layout, i, js, offsetY, 1) {
			drawStroke(target, bounds, u.stroke, parseColor(u.color))
		}
	}
}

type jsonSpan struct {
	End              int     `json:"end"`
	Family           string  `json:"family"`
	Size             float32 `json:"size"`
	Weight           int     `json:"weight"`
	Italic           bool    `json:"italic"`
	Color            string  `json:"color"`
	Background       string  `json:"background"`
	BackgroundRadius float32 `json:"backgroundRadius"`
	PaddingX         float32 `json:"paddingX"`
	Underline        bool    `json:"underline"`
	Strikethrough    bool    `json:"strikethrough"`
	URL              string  `json:"url"`
}

func jsonSpansOf(encoded string) []jsonSpan {
	if encoded == "" {
		return nil
	}
	var out []jsonSpan
	if json.Unmarshal([]byte(encoded), &out) != nil {
		return nil
	}
	return out
}

// spansFromJSON decodes the renderer's span list into the text engine's
// encoded span format.
func spansFromJSON(encoded string) string {
	if encoded == "" {
		return ""
	}
	var spans []jsonSpan
	if err := json.Unmarshal([]byte(encoded), &spans); err != nil {
		return ""
	}
	out := make([]text.Span, len(spans))
	for i, s := range spans {
		out[i] = text.Span{End: s.End, Family: s.Family, Size: s.Size, Weight: s.Weight, Italic: s.Italic, Color: s.Color, Background: s.Background, BackgroundRadius: s.BackgroundRadius, PaddingX: s.PaddingX}
	}
	return text.EncodeSpans(out)
}

type underlineStroke struct {
	stroke text.Stroke
	color  string
}

// underlineStrokes returns the underline and strikethrough strokes of a
// line's decorated spans, and underlines for the hovered link span, in
// device pixels at scale.
func (r *renderer) underlineStrokes(command renderCommand, layout *text.Layout, li int, js []jsonSpan, offsetY float64, scale float32) []underlineStroke {
	var out []underlineStroke
	line := &layout.Lines[li]
	from := 0
	for k, s := range js {
		start := from
		from = max(s.End, from)
		under := s.Underline || (k == command.HoverSpan && s.URL != "")
		if !under && !s.Strikethrough {
			continue
		}
		i, j := -1, -1
		for gi, g := range line.Glyphs {
			if g.Cluster >= start && g.Cluster < from {
				if i < 0 {
					i = gi
				}
				j = gi + 1
			}
		}
		if i < 0 {
			continue
		}
		clr := s.Color
		if clr == "" {
			clr = command.Color
		}
		if under {
			for _, st := range r.native.Decorate(layout, li, i, j, float32(command.X), float32(offsetY), scale, text.SolidUnderline, text.LineStyle{}) {
				out = append(out, underlineStroke{stroke: st, color: clr})
			}
		}
		if s.Strikethrough {
			for _, st := range r.native.Decorate(layout, li, i, j, float32(command.X), float32(offsetY), scale, text.Strikethrough, text.LineStyle{}) {
				out = append(out, underlineStroke{stroke: st, color: clr})
			}
		}
	}
	return out
}

func drawStroke(target *image.RGBA, bounds image.Rectangle, st text.Stroke, clr color.NRGBA) {
	x0, x1 := int(math.Floor(float64(st.X0))), int(math.Ceil(float64(st.X1)))
	for y := int(math.Floor(float64(st.Top))); y < int(math.Ceil(float64(st.Bottom))); y++ {
		if y < bounds.Min.Y || y >= bounds.Max.Y {
			continue
		}
		cov := float64(min(st.Bottom, float32(y+1)) - max(st.Top, float32(y)))
		if cov <= 0 {
			continue
		}
		for x := max(x0, bounds.Min.X); x < min(x1, bounds.Max.X); x++ {
			blendPixel(target, x, y, clr, cov)
		}
	}
}

// spanBoxCommands turns the background boxes of a line's spans into rect
// commands at the command's origin.
func spanBoxCommands(command renderCommand, line *text.Line, spans []text.Span, offsetY float64) []renderCommand {
	var out []renderCommand
	for _, box := range line.SpanBoxes(spans) {
		sp := spans[box.Span]
		out = append(out, renderCommand{
			X: command.X + float64(box.X), Y: offsetY + float64(line.Y),
			Width: float64(box.Width), Height: float64(line.Height),
			Color: sp.Background, Radius: float64(sp.BackgroundRadius), Clip: command.Clip,
		})
	}
	return out
}

// textCoverage corrects the coverage a of a glyph of straight color c as
// Direct2D blends text: contrast enhanced the darker c is, plus boost for
// thin glyphs, and gamma corrected with the ratios g.
func textCoverage(a float32, c [3]float32, contrast, boost float32, g [4]float32) float32 {
	k := contrast*min(max(3-4*(0.30*c[0]+0.59*c[1]+0.11*c[2]), 0), 1) + boost
	a = a * (k + 1) / (a*k + 1)
	f := 0.25*c[0] + 0.5*c[1] + 0.25*c[2]
	return min(max(a+a*(1-a)*((g[0]*f+g[1])*a+(g[2]*f+g[3])), 0), 1)
}

// subpixelCoverage does the same for each subpixel of a subpixel glyph.
func subpixelCoverage(a, c [3]float32, contrast, boost float32, g [4]float32) [3]float32 {
	k := contrast*min(max(3-4*(0.30*c[0]+0.59*c[1]+0.11*c[2]), 0), 1) + boost
	for i := range a {
		v := a[i] * (k + 1) / (a[i]*k + 1)
		a[i] = min(max(v+v*(1-v)*((g[0]*c[i]+g[1])*v+(g[2]*c[i]+g[3])), 0), 1)
	}
	return a
}

// blitGlyph composites a rasterized glyph: color atlas pixels are
// premultiplied RGBA, mask atlas pixels are coverage scaled by clr,
// subpixel pixels are per-channel coverage blended against bg.
func blitGlyph(target *image.RGBA, bounds image.Rectangle, maskAtlas, colorAtlas *scene.Atlas, gi text.GlyphImage, x, y int, clr, bg color.NRGBA, contrast, subpixelContrast, boost float32, gamma [4]float32) {
	rect := image.Rect(x, y, x+int(gi.W), y+int(gi.H)).Intersect(bounds)
	if rect.Empty() || clr.A == 0 {
		return
	}
	atlas := maskAtlas
	if gi.Colored || gi.Subpixel {
		atlas = colorAtlas
	}
	for py := rect.Min.Y; py < rect.Max.Y; py++ {
		row := (int(gi.Y)+py-y)*atlas.W + int(gi.X)
		dst := target.PixOffset(rect.Min.X, py)
		for px := rect.Min.X; px < rect.Max.X; px++ {
			var src color.NRGBA
			if gi.Colored {
				p := atlas.Pix[(row+px-x)*4:]
				src = color.NRGBAModel.Convert(color.RGBA{R: p[0], G: p[1], B: p[2], A: p[3]}).(color.NRGBA)
			} else {
				if gi.Subpixel {
					p := atlas.Pix[(row+px-x)*4:]
					channels := subpixelCoverage(
						[3]float32{float32(p[0]) / 255, float32(p[1]) / 255, float32(p[2]) / 255},
						[3]float32{float32(clr.R) / 255, float32(clr.G) / 255, float32(clr.B) / 255},
						subpixelContrast, boost, gamma)
					src = color.NRGBA{
						R: uint8(float32(bg.R) + (float32(clr.R)-float32(bg.R))*channels[0]),
						G: uint8(float32(bg.G) + (float32(clr.G)-float32(bg.G))*channels[1]),
						B: uint8(float32(bg.B) + (float32(clr.B)-float32(bg.B))*channels[2]),
						A: 255,
					}
				} else {
					cov := textCoverage(float32(atlas.Pix[row+px-x])/255,
						[3]float32{float32(clr.R) / 255, float32(clr.G) / 255, float32(clr.B) / 255},
						contrast, boost, gamma)
					src = color.NRGBA{R: clr.R, G: clr.G, B: clr.B, A: uint8(cov * float32(clr.A))}
				}
			}
			if src.A == 0 {
				dst += 4
				continue
			}
			blendNRGBA(target.Pix[dst:dst+4], src)
			dst += 4
		}
	}
}

// blendNRGBA draws src over a premultiplied RGBA destination pixel.
func blendNRGBA(dst []byte, src color.NRGBA) {
	if src.A == 255 {
		dst[0] = src.R
		dst[1] = src.G
		dst[2] = src.B
		dst[3] = 255
		return
	}
	a := uint32(src.A)
	inv := 255 - a
	dst[0] = byte((uint32(src.R)*a + uint32(dst[0])*inv) / 255)
	dst[1] = byte((uint32(src.G)*a + uint32(dst[1])*inv) / 255)
	dst[2] = byte((uint32(src.B)*a + uint32(dst[2])*inv) / 255)
	dst[3] = byte((a*255 + uint32(dst[3])*inv) / 255)
}
