//go:build js

package text

import (
	"encoding/json"
	"syscall/js"
	"unicode"
)

// browserEngine measures with the page's canvas, one JS call per
// paragraph: vuedrawMeasureRuns walks rune prefixes so kerning survives
// in the per-rune advances. Drawing stays with the Canvas2D presenter,
// which fills whole strings, so glyphs carry positions only.
type browserEngine struct {
	stubEngine
}

func newEngine() engine { return &browserEngine{} }

func measureBrowserRunes(text []rune, f *Font, weight int) []float32 {
	advances := make([]float32, len(text))
	for i := range advances {
		advances[i] = f.Size / 2
	}
	if len(text) == 0 {
		return advances
	}
	result := js.Global().Call("vuedrawMeasureRuns", string(text), f.Size, weight)
	if result.Type() != js.TypeString {
		return advances
	}
	var widths []float64
	if err := json.Unmarshal([]byte(result.String()), &widths); err != nil || len(widths) != len(text) {
		return advances
	}
	previous := 0.0
	for i, width := range widths {
		advances[i] = float32(width - previous)
		previous = width
	}
	return advances
}

func breakableRune(r rune) bool {
	return r == ' ' || r == '\t' ||
		unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r)
}

func (e *browserEngine) shape(text []rune, style Style, spans []Span, width float32, rtl, wholeWords bool) []shapedLine {
	f := e.font(style)
	advances := measureBrowserRunes(text, f, style.weight())
	line := func(start, end int) shapedLine {
		run := shapedRun{font: f, start: start, end: end}
		x := float32(0)
		for i := start; i < end; i++ {
			run.glyphs = append(run.glyphs, Glyph{Font: f, X: x, Advance: advances[i], Cluster: i, RTL: rtl})
			x += advances[i]
		}
		return shapedLine{start: start, end: end, runs: []shapedRun{run}}
	}
	if len(text) == 0 || width <= 0 {
		return []shapedLine{line(0, len(text))}
	}
	var lines []shapedLine
	start := 0
	x := float32(0)
	breakAfter := -1
	for i, r := range text {
		advance := advances[i]
		if x+advance > width && i > start {
			end := i
			if breakAfter >= start {
				end = breakAfter + 1
			}
			lines = append(lines, line(start, end))
			start = end
			x = 0
			for k := start; k < i; k++ {
				x += advances[k]
			}
			breakAfter = -1
		}
		x += advance
		if breakableRune(r) {
			breakAfter = i
		}
	}
	return append(lines, line(start, len(text)))
}
