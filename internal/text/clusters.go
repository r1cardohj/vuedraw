//go:build js || android

package text

import (
	"math"
	"slices"
	"unicode"

	"github.com/go-text/typesetting/bidi"
	"github.com/go-text/typesetting/segmenter"
)

// clusterEngine lays out text with a text stack that measures and draws
// text, rather than giving glyphs: a browser's canvas, Android's Paint.
// The engine's glyphs are grapheme clusters, measured within their words,
// which keeps the fonts' kerning, and drawn alone; a word of a script
// that joins or reorders its letters (Arabic, the scripts of India, …) is
// one glyph, drawn whole. go-text's segmenter finds the clusters and
// where lines may break, and its bidi package the direction of runs. The
// text stack's engine embeds it, and gives it its fonts and measures.
type clusterEngine struct {
	shapeScratch
	host clusterHost
	// emoji are the twins of fonts that draw emoji, unshaded: emoji
	// keep their colors whatever the text's.
	emoji map[*Font]*Font
	// glyphs are the texts of the glyphs of the Fonts made since the
	// System last let go of them.
	glyphs *glyphTexts
	// words caches the pen positions of the clusters of words.
	words map[wordKey][]float32
	seg   segmenter.Segmenter
	para  bidi.Paragraph
}

// clusterHost is the text stack of a clusterEngine.
type clusterHost interface {
	// font returns the font of a style at its size.
	font(style Style) *Font
	// measure returns how wide text is in f, kerned unless noKern.
	measure(f *Font, text string, noKern bool) float32
	// pens returns the pen positions of the boundaries of the clusters
	// of a word, bounds into text, from 0 at its start, as the stack lays
	// the word out, or nil for the engine to measure them.
	pens(f *Font, text []rune, bounds []int, noKern bool) []float32
}

// runHost is a clusterHost that lays a piece of a word out within the
// word around it, in the direction of its run, as Android's TextView lays
// out a span (Paint.getRunAdvance, Canvas.drawTextRun): letters that join
// keep their forms where the word's style changes, a tajweed rule's color
// say. A browser's canvas shapes only what it draws, and isn't one.
type runHost interface {
	// measureRun returns how wide runes run.start to run.end of text are,
	// laid out within the whole of text in run's direction.
	measureRun(f *Font, text []rune, run textRun, noKern bool) float32
}

// textRun is the piece of a glyph's text that the glyph draws, runes
// [start, end), the rest the text around it; end is 0 for a glyph that
// draws its whole text.
type textRun struct {
	start, end int
	rtl        bool
}

// glyphTexts are the texts of glyphs, by ID: the engine's glyphs are
// texts drawn whole. A Font keeps the table of its time, so that a layout
// kept after the System let go of it still draws.
ty