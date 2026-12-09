package text

import (
	"slices"
	"strings"
)

// A long multi-paragraph document, as a Markdown source TextArea, is laid
// out in chunks: layouts of contiguous substrings that end on a paragraph
// boundary, so each chunk's lines break as in one layout of the whole.
// An edit reshapes only the chunks whose text changed; unchanged pieces
// hit the ordinary Params cache. Long single paragraphs without newlines
// stay one layout (platform engines may window them separately).

// chunkRunes is the most runes a document chunk lays out before it ends
// at a paragraph boundary; a variable for tests.
var chunkRunes = 2048

// documentChunks reports whether p is large enough to lay out in
// paragraph-boundary chunks rather than one shape of the whole string.
func documentChunks(p Params) bool {
	if chunkRunes <= 0 || p.MaxLines > 0 || p.TruncateMiddle || p.TruncateStart ||
		p.Balance || p.Pretty || p.Justify || p.Indent > 0 || p.Spans != "" || p.NoWrap {
		return false
	}
	// Byte length is a cheap lower bound on rune count for ASCII-heavy
	// Markdown; UTF-8 only over-estimates, and splitDocumentChunks no-ops
	// when the rune count still fits one chunk.
	if len(p.Text) <= chunkRunes || !strings.ContainsRune(p.Text, '\n') {
		return false
	}
	return true
}

// splitDocumentChunks cuts text into contiguous pieces of at most
// maxRunes each, ending on a newline when one falls in range so wrapping
// never straddles a chunk edge. A single paragraph longer than maxRunes
// is kept whole.
func splitDocumentChunks(text string, maxRunes int) []string {
	if maxRunes <= 0 {
		return []string{text}
	}
	runes := []rune(text)
	n := len(runes)
	if n <= maxRunes {
		return []string{text}
	}
	var out []string
	for start := 0; start < n; {
		limit := min(start+maxRunes, n)
		end := limit
		if end < n {
			lastNL := -1
			for i := start; i < limit; i++ {
				if runes[i] == '\n' {
					lastNL = i
				}
			}
			if lastNL >= start {
				end = lastNL + 1
			} else {
				for end < n && runes[end] != '\n' {
					end++
				}
				if end < n {
					end++
				}
			}
		}
		out = append(out, string(runes[start:end]))
		start = end
	}
	return out
}

// layoutDocumentChunks lays out p as paragraph-boundary chunks and merges
// them into one Layout with the same rune indices, line boxes, carets and
// hit-testing as s.layout(p). The caller holds s.mu.
func (s *System) layoutDocumentChunks(p Params) *cached {
	parts := splitDocumentChunks(p.Text, chunkRunes)
	if len(parts) <= 1 {
		return s.layout(p)
	}
	runes := []rune(p.Text)
	c := &cached{layout: Layout{Params: p, Runes: runes}}
	l := &c.layout
	y := float32(0)
	off := 0
	for i, part := range parts {
		// A non-final chunk ends on the newline that separates it from the
		// next. Laying that newline out as the chunk's own trailing empty
		// paragraph would insert a phantom line the whole document does
		// not have; drop it here and advance the rune offset over it.
		text := part
		boundaryNL := false
		if i+1 < len(parts) && strings.HasSuffix(part, "\n") {
			text = part[:len(part)-1]
			boundaryNL = true
		}
		cp := p
		cp.Text = text
		piece := s.layoutPiece(cp)
		for _, line := range piece.Lines {
			nl := line
			nl.Start += off
			nl.End += off
			nl.Y += y
			nl.Baseline += y
			nl.carets, nl.stops, nl.upstream = nil, nil, nil
			if len(line.Glyphs) > 0 {
				nl.Glyphs = slices.Clone(line.Glyphs)
				for gi := range nl.Glyphs {
					nl.Glyphs[gi].Cluster += off
					nl.Glyphs[gi].Y += y
				}
			}
			l.Lines = append(l.Lines, nl)
		}
		l.Width = max(l.Width, piece.Width)
		y += piece.Height
		off += len(piece.Runes)
		if boundaryNL {
			off++
		}
	}
	l.Height = y
	return c
}

// layoutPiece returns a layout of p, a document chunk, from the cache or
// by shaping. The caller holds s.mu. p must not itself be document-chunked
// (pieces go through s.layout directly).
func (s *System) layoutPiece(p Params) *Layout {
	if c, ok := s.layouts[p]; ok {
		s.useLayout(c)
		return &c.layout
	}
	p.Text = strings.Clone(p.Text)
	p.Spans = strings.Clone(p.Spans)
	p.Ellipsis = strings.Clone(p.Ellipsis)
	p.Style.Family = strings.Clone(p.Style.Family)
	p.Style.Features = strings.Clone(p.Style.Features)
	p.Style.Lang = strings.Clone(p.Style.Lang)
	c := s.layout(p)
	c.bytes = layoutBytes(c)
	if c.bytes <= maxLayoutBytes || c.bytes <= maxLargeLayoutBytes && s.roomBesideLive(c.bytes) {
		for s.oldest != nil && (s.overLayoutBudget(c.bytes) || len(s.layouts) >= maxLayouts) {
			s.removeLayout(s.oldest)
		}
		s.layouts[c.layout.Params] = c
		s.layoutBytes += c.bytes
		s.useLayout(c)
	}
	return &c.layout
}
