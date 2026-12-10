package markdown

import "sync"

// maxIncrementalSource keeps the incremental cache from doubling the memory of
// pathologically large documents. Beyond it Parse falls back to a full pass.
const maxIncrementalSource = 8 << 20

// incrementalGroup is how many top-level chunks share one cache entry. Parsing
// chunks one by one costs a Goldmark parser context each; grouping them keeps
// the cold pass in the same range as a whole-document parse while an edit still
// re-parses at most one small group.
const incrementalGroup = 16

// Parse converts Markdown to the JSON AST shared with the Vue renderer.
//
// It is incremental: the source is cut into top-level chunks at boundaries
// where no block can continue across them (blank lines outside fenced code,
// merged through loose lists, block quotes and indented code), and chunks are
// grouped into small cache entries. A group whose bytes are unchanged since the
// previous parse reuses its parsed nodes, so an edit re-parses only the group
// it touched. Documents with constructs whose meaning is document-global (link
// reference definitions, HTML blocks) or ambiguous indentation (leading tabs)
// take the full pass.
//
// Signatures stay attached to the nodes they were computed for, so unchanged
// blocks keep the same key across edits.
func Parse(source string) Node {
	parseMu.Lock()
	defer parseMu.Unlock()
	if parseCache != nil && parseCache.source == source {
		return documentNode(parseCache.nodes)
	}
	if len(source) <= maxIncrementalSource {
		if split := splitIncremental([]byte(source)); split.safe {
			groups := groupIncremental([]byte(source), split.chunks)
			if nodes, byGroup, ok := parseGroups(groups); ok {
				parseCache = &incrementalCache{source: source, nodes: nodes, byGroup: byGroup}
				return documentNode(nodes)
			}
		}
	}
	root := parseFull(source)
	parseCache = &incrementalCache{source: source, nodes: root.Children}
	return root
}

// resetParseCache drops the previous document; tests and cold-cache benchmarks
// use it to force a full first pass.
func resetParseCache() {
	parseMu.Lock()
	parseCache = nil
	parsedGroups = 0
	parseMu.Unlock()
}

var (
	parseMu      sync.Mutex
	parseCache   *incrementalCache
	parsedGroups int // groups sent through Goldmark, for tests and benchmarks
)

type incrementalCache struct {
	source  string
	nodes   []Node
	byGroup map[string][]Node
}

type incrementalRange struct {
	start int
	end   int
}

type incrementalSplit struct {
	chunks []incrementalRange
	safe   bool
}

func documentNode(nodes []Node) Node {
	return Node{Kind: "document", Children: append([]Node(nil), nodes...)}
}

// groupIncremental merges up to incrementalGroup adjacent chunks into one
// cache entry. The ranges stay contiguous, so blank lines between chunks are
// part of the group's source and its parse matches a whole-document parse.
func groupIncremental(source []byte, chunks []incrementalRange) []string {
	groups := make([]string, 0, (len(chunks)+incrementalGroup-1)/incrementalGroup)
	for start := 0; start < len(chunks); start += incrementalGroup {
		end := min(start+incrementalGroup, len(chunks))
		groups = append(groups, string(source[chunks[start].start:chunks[end-1].end]))
	}
	return groups
}

// parseGroups maps every group to its top-level nodes, reusing the previous
// document's nodes when the group bytes match. A group that parses to nothing
// means the split cut through a construct the scanner does not understand, so
// the caller must retry with a full pass.
func parseGroups(groups []string) ([]Node, map[string][]Node, bool) {
	nodes := make([]Node, 0, len(groups))
	byGroup := make(map[string][]Node, len(groups))
	for _, group := range groups {
		if cached, ok := byGroup[group]; ok {
			nodes = append(nodes, cached...)
			continue
		}
		if parseCache != nil {
			if cached, ok := parseCache.byGroup[group]; ok && len(cached) > 0 {
				byGroup[group] = cached
				nodes = append(nodes, cached...)
				continue
			}
		}
		fragment := parseFull(group)
		parsedGroups++
		if len(fragment.Children) == 0 {
			return nil, nil, false
		}
		byGroup[group] = fragment.Children
		nodes = append(nodes, fragment.Children...)
	}
	return nodes, byGroup, true
}

// splitIncremental cuts source into contiguous top-level chunks. Chunks are
// contiguous slices of the original bytes, so parsing one yields exactly what
// a full parse yields for that range as long as no block state crosses a
// boundary. The merge rules below cover the constructs that can cross blank
// lines; constructs the scanner cannot model mark the split unsafe.
func splitIncremental(source []byte) incrementalSplit {
	lines := splitSourceLines(source)
	result := incrementalSplit{safe: true}
	for i := 0; i < len(lines); {
		first := lineBytes(source, lines[i])
		if isBlankLine(first) {
			i++
			continue
		}
		start := i
		if !safeLine(first) {
			result.safe = false
		}
		fenceChar, fenceLen, inFence := byte(0), 0, false
		if ch, n, ok := fenceOpening(first); ok {
			inFence, fenceChar, fenceLen = true, ch, n
		}
		last := i
		i++
		for i < len(lines) {
			line := lineBytes(source, lines[i])
			if inFence {
				if fenceClosing(line, fenceChar, fenceLen) {
					inFence = false
				}
				// Blank lines are code content inside a fence.
				last = i
				i++
				continue
			}
			if ch, n, ok := fenceOpening(line); ok {
				inFence, fenceChar, fenceLen = true, ch, n
				last = i
				i++
				continue
			}
			if !safeLine(line) {
				result.safe = false
			}
			if isBlankLine(line) {
				next := i
				for next < len(lines) && isBlankLine(lineBytes(source, lines[next])) {
					next++
				}
				if next >= len(lines) || !continuesChunk(first, lineBytes(source, lines[next])) {
					break
				}
				// The blank lines stay inside the chunk so a loose list keeps
				// its tightness when parsed alone.
				i = next
				last = next
				continue
			}
			last = i
			i++
		}
		result.chunks = append(result.chunks, incrementalRange{
			start: lines[start].start,
			end:   lines[last].end,
		})
		i = last + 1
	}
	return result
}

type sourceLine struct {
	start int
	end   int // one past the newline
	text  int // one past the last non-newline byte
}

func splitSourceLines(source []byte) []sourceLine {
	if len(source) == 0 {
		return nil
	}
	lines := make([]sourceLine, 0, 64)
	for start := 0; start < len(source); {
		end := start
		for end < len(source) && source[end] != '\n' {
			end++
		}
		text := end
		if text > start && source[text-1] == '\r' {
			text--
		}
		next := end
		if next < len(source) {
			next++
		}
		lines = append(lines, sourceLine{start: start, text: text, end: next})
		start = next
	}
	return lines
}

func lineBytes(source []byte, line sourceLine) []byte {
	return source[line.start:line.text]
}

// safeLine reports whether a line outside a fence leaves the split semantics
// identical to a whole-document parse. Link reference definitions are visible
// to every block, HTML blocks can swallow blank lines, and leading tabs make
// CommonMark indentation (and thus list continuation) ambiguous here.
func safeLine(line []byte) bool {
	return !hasLeadingTab(line) && !isReferenceDefinition(line) && !startsHTML(line)
}

func isBlankLine(line []byte) bool {
	for _, ch := range line {
		switch ch {
		case ' ', '\t', '\r':
		default:
			return false
		}
	}
	return true
}

func indentWidth(line []byte) int {
	i := 0
	for i < len(line) && line[i] == ' ' {
		i++
	}
	return i
}

func hasLeadingTab(line []byte) bool {
	i := indentWidth(line)
	return i < len(line) && line[i] == '\t'
}

func startsHTML(line []byte) bool {
	i := indentWidth(line)
	return i <= 3 && i < len(line) && line[i] == '<'
}

func isReferenceDefinition(line []byte) bool {
	i := indentWidth(line)
	if i > 3 || i >= len(line) || line[i] != '[' {
		return false
	}
	for j := i + 1; j < len(line); j++ {
		switch line[j] {
		case ']':
			return j+1 < len(line) && line[j+1] == ':'
		case '[':
			return false
		}
	}
	return false
}

func fenceOpening(line []byte) (byte, int, bool) {
	i := 0
	for i < len(line) && line[i] == ' ' && i < 4 {
		i++
	}
	if i > 3 || i >= len(line) {
		return 0, 0, false
	}
	ch := line[i]
	if ch != '`' && ch != '~' {
		return 0, 0, false
	}
	j := i
	for j < len(line) && line[j] == ch {
		j++
	}
	if j-i < 3 {
		return 0, 0, false
	}
	if ch == '`' {
		for k := j; k < len(line); k++ {
			if line[k] == '`' {
				return 0, 0, false
			}
		}
	}
	return ch, j - i, true
}

func fenceClosing(line []byte, ch byte, length int) bool {
	i := 0
	for i < len(line) && line[i] == ' ' && i < 4 {
		i++
	}
	if i > 3 {
		return false
	}
	j := i
	for j < len(line) && line[j] == ch {
		j++
	}
	if j-i < length {
		return false
	}
	for ; j < len(line); j++ {
		if line[j] != ' ' && line[j] != '\t' {
			return false
		}
	}
	return true
}

// listMarker reports 'u' for a bullet item and 'o' for an ordered one.
func listMarker(line []byte) (byte, bool) {
	i := indentWidth(line)
	if i > 3 || i >= len(line) {
		return 0, false
	}
	switch ch := line[i]; ch {
	case '-', '*', '+':
		if i+1 >= len(line) || line[i+1] == ' ' || line[i+1] == '\t' {
			return 'u', true
		}
		return 0, false
	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		j := i
		for j < len(line) && line[j] >= '0' && line[j] <= '9' && j-i < 10 {
			j++
		}
		if j-i <= 9 && j < len(line) && (line[j] == '.' || line[j] == ')') {
			if j+1 >= len(line) || line[j+1] == ' ' || line[j+1] == '\t' {
				return 'o', true
			}
		}
	}
	return 0, false
}

func isQuoteLine(line []byte) bool {
	i := indentWidth(line)
	return i <= 3 && i < len(line) && line[i] == '>'
}

// continuesChunk reports whether the first line of the next chunk can continue
// the block that started with first. Merging is always safe (the chunk stays a
// contiguous slice); failing to merge a continued block is what breaks
// equivalence, so the rules lean toward merging.
func continuesChunk(first, next []byte) bool {
	if firstKind, ok := listMarker(first); ok {
		if indentWidth(next) > 0 {
			// A paragraph or code block belonging to the item.
			return true
		}
		nextKind, ok := listMarker(next)
		// A loose list keeps its items in one chunk.
		return ok && nextKind == firstKind
	}
	if isQuoteLine(first) {
		return isQuoteLine(next)
	}
	if indentWidth(first) >= 4 {
		return indentWidth(next) >= 4
	}
	return false
}
