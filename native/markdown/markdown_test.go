package markdown

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

const sampleDoc = `# Title

A paragraph with **bold**, *italic*, ` + "`code`" + `, [link](https://example.com "t"), and www.example.com autolink.

- item one
- [x] done task
- [ ] open task

1. first
2. second

> quote line

` + "```go" + `
fmt.Println("hi")
` + "```" + `

| a | b |
|:--|--:|
| 1 | 2 |

~~gone~~

---
`

func findNode(root Node, kind string) (Node, bool) {
	if root.Kind == kind {
		return root, true
	}
	for _, child := range root.Children {
		if found, ok := findNode(child, kind); ok {
			return found, ok
		}
	}
	return Node{}, false
}

func collectNodes(root Node, kind string) []Node {
	var out []Node
	if root.Kind == kind {
		out = append(out, root)
	}
	for _, child := range root.Children {
		out = append(out, collectNodes(child, kind)...)
	}
	return out
}

func TestParseConstructs(t *testing.T) {
	root := Parse(sampleDoc)
	if root.Kind != "document" {
		t.Fatalf("root kind = %q", root.Kind)
	}

	heading, ok := findNode(root, "heading")
	if !ok || heading.Level != 1 {
		t.Fatalf("heading = %+v, ok = %v", heading, ok)
	}

	emphasis := collectNodes(root, "emphasis")
	if len(emphasis) != 2 {
		t.Fatalf("emphasis count = %d, want 2 (bold + italic)", len(emphasis))
	}
	levels := map[int]bool{}
	for _, node := range emphasis {
		levels[node.Level] = true
	}
	if !levels[1] || !levels[2] {
		t.Fatalf("emphasis levels = %v, want 1 and 2", levels)
	}

	link, ok := findNode(root, "link")
	if !ok || link.URL != "https://example.com" || link.Title != "t" {
		t.Fatalf("link = %+v, ok = %v", link, ok)
	}

	codeBlock, ok := findNode(root, "codeBlock")
	if !ok || codeBlock.Language != "go" || !strings.Contains(codeBlock.Text, `fmt.Println("hi")`) {
		t.Fatalf("codeBlock = %+v, ok = %v", codeBlock, ok)
	}

	if _, ok := findNode(root, "codeSpan"); !ok {
		t.Fatal("codeSpan missing")
	}

	checkboxes := collectNodes(root, "taskCheckBox")
	if len(checkboxes) != 2 || !checkboxes[0].Checked || checkboxes[1].Checked {
		t.Fatalf("taskCheckBox = %+v", checkboxes)
	}

	lists := collectNodes(root, "list")
	if len(lists) != 2 || lists[0].Ordered || !lists[1].Ordered || lists[1].Start != 1 {
		t.Fatalf("lists = %+v", lists)
	}

	if _, ok := findNode(root, "blockquote"); !ok {
		t.Fatal("blockquote missing")
	}
	if _, ok := findNode(root, "strikethrough"); !ok {
		t.Fatal("strikethrough missing")
	}
	if _, ok := findNode(root, "thematicBreak"); !ok {
		t.Fatal("thematicBreak missing")
	}

	cells := collectNodes(root, "tableCell")
	if len(cells) != 4 {
		t.Fatalf("tableCell count = %d, want 4", len(cells))
	}
	if cells[0].Alignment != "left" || cells[1].Alignment != "right" {
		t.Fatalf("header alignments = %q, %q", cells[0].Alignment, cells[1].Alignment)
	}

	if _, ok := findNode(root, "table"); !ok {
		t.Fatal("table missing")
	}
	if _, ok := findNode(root, "tableRow"); !ok {
		t.Fatal("tableRow missing")
	}
}

func TestTopLevelBlockSignatures(t *testing.T) {
	first := Parse("# Title\n\nfirst\n\nsecond\n")
	second := Parse("# Title\n\nfirst\n\nsecond\n")
	if len(first.Children) != 3 || len(second.Children) != 3 {
		t.Fatalf("children = %d, %d, want 3", len(first.Children), len(second.Children))
	}
	for i := range first.Children {
		if first.Children[i].Signature == "" || first.Children[i].Signature != second.Children[i].Signature {
			t.Fatalf("block %d signatures = %q, %q", i, first.Children[i].Signature, second.Children[i].Signature)
		}
	}
	edited := Parse("# Title\n\nfirst edit\n\nsecond\n")
	if first.Children[1].Signature == edited.Children[1].Signature {
		t.Fatal("edited block kept its signature")
	}
	if first.Children[2].Signature != edited.Children[2].Signature {
		t.Fatal("unchanged block lost its signature")
	}
}

func largeDocument() string {
	chunk := sampleDoc + "\n" + strings.Repeat("More prose with **emphasis** and `code`.\n\n", 20)
	target := 100 * 1024
	var builder strings.Builder
	for builder.Len() < target {
		builder.WriteString(chunk)
	}
	return builder.String()
}

func BenchmarkParseSmall(b *testing.B) {
	b.SetBytes(int64(len(sampleDoc)))
	for b.Loop() {
		resetParseCache()
		Parse(sampleDoc)
	}
}

func BenchmarkParseLarge(b *testing.B) {
	doc := largeDocument()
	b.SetBytes(int64(len(doc)))
	for b.Loop() {
		resetParseCache()
		Parse(doc)
	}
}

// BenchmarkParseEditLarge measures the incremental path: the source has one
// edited paragraph, so only the group holding it goes through Goldmark.
func BenchmarkParseEditLarge(b *testing.B) {
	base := largeDocument()
	const variants = 64
	sources := make([]string, variants)
	for i := range sources {
		sources[i] = strings.Replace(base, "More prose with", "More prose "+strconv.Itoa(i)+" with", 1)
	}
	resetParseCache()
	Parse(base)
	b.SetBytes(int64(len(base)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Parse(sources[i%variants])
	}
}

// uniqueLargeDocument avoids repeated chunk text, so the cold benchmark
// measures the chunked first pass rather than same-text reuse inside it.
func uniqueLargeDocument() string {
	const target = 100 * 1024
	var builder strings.Builder
	for i := 0; builder.Len() < target; i++ {
		fmt.Fprintf(&builder,
			"## Section %d\n\nParagraph %d with **bold**, `code`, and [link](https://example.com/%d).\n\n- item %d\n- item %d\n\n",
			i, i, i, i, i+1,
		)
	}
	return builder.String()
}

func BenchmarkParseUniqueLarge(b *testing.B) {
	doc := uniqueLargeDocument()
	b.SetBytes(int64(len(doc)))
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		resetParseCache()
		Parse(doc)
	}
}

func BenchmarkParseEditUniqueLarge(b *testing.B) {
	base := uniqueLargeDocument()
	const variants = 64
	sources := make([]string, variants)
	for i := range sources {
		sources[i] = strings.Replace(base, "Paragraph 0 with", "Paragraph 0 edited "+strconv.Itoa(i)+" with", 1)
	}
	resetParseCache()
	Parse(base)
	b.SetBytes(int64(len(base)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Parse(sources[i%variants])
	}
}

// BenchmarkParseEncode* adds what markdown.parse actually returns over the
// invoke bridge: the full AST JSON the JS side then parses.

func BenchmarkParseEncodeSmall(b *testing.B) {
	b.SetBytes(int64(len(sampleDoc)))
	for b.Loop() {
		resetParseCache()
		if _, err := json.Marshal(Parse(sampleDoc)); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseEncodeLarge(b *testing.B) {
	doc := largeDocument()
	resetParseCache()
	encoded, err := json.Marshal(Parse(doc))
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(doc)))
	b.ReportMetric(float64(len(encoded)), "json-B")
	b.ResetTimer()
	for b.Loop() {
		resetParseCache()
		if _, err := json.Marshal(Parse(doc)); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkParseEditEncodeLarge is the full invoke-side cost of one edit:
// incremental parse plus re-encoding the whole AST for the bridge.
func BenchmarkParseEditEncodeLarge(b *testing.B) {
	base := largeDocument()
	const variants = 64
	sources := make([]string, variants)
	for i := range sources {
		sources[i] = strings.Replace(base, "More prose with", "More prose "+strconv.Itoa(i)+" with", 1)
	}
	resetParseCache()
	Parse(base)
	b.SetBytes(int64(len(base)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := json.Marshal(Parse(sources[i%variants])); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkParseJSON* measure the path markdown.parse actually runs: the
// document JSON built from per-group encodings, without re-encoding unchanged
// groups.

func BenchmarkParseJSONSmall(b *testing.B) {
	b.SetBytes(int64(len(sampleDoc)))
	for b.Loop() {
		resetParseCache()
		if _, err := ParseJSON(sampleDoc); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseJSONUniqueLarge(b *testing.B) {
	doc := uniqueLargeDocument()
	b.SetBytes(int64(len(doc)))
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		resetParseCache()
		if _, err := ParseJSON(doc); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseEditJSONLarge(b *testing.B) {
	base := largeDocument()
	const variants = 64
	sources := make([]string, variants)
	for i := range sources {
		sources[i] = strings.Replace(base, "More prose with", "More prose "+strconv.Itoa(i)+" with", 1)
	}
	resetParseCache()
	if _, err := ParseJSON(base); err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(base)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := ParseJSON(sources[i%variants]); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseEditJSONUniqueLarge(b *testing.B) {
	base := uniqueLargeDocument()
	const variants = 64
	sources := make([]string, variants)
	for i := range sources {
		sources[i] = strings.Replace(base, "Paragraph 0 with", "Paragraph 0 edited "+strconv.Itoa(i)+" with", 1)
	}
	resetParseCache()
	if _, err := ParseJSON(base); err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(base)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := ParseJSON(sources[i%variants]); err != nil {
			b.Fatal(err)
		}
	}
}
