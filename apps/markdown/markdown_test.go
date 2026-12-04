package main

import (
	"encoding/json"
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

func TestParseCommandRoundTrip(t *testing.T) {
	payload, err := json.Marshal(parseRequest{Source: "# hi"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := parseCommand(string(payload))
	if err != nil {
		t.Fatal(err)
	}
	var root Node
	if err := json.Unmarshal([]byte(result), &root); err != nil {
		t.Fatal(err)
	}
	heading, ok := findNode(root, "heading")
	if !ok || heading.Level != 1 {
		t.Fatalf("heading = %+v, ok = %v", heading, ok)
	}
	if _, err := parseCommand("not json"); err == nil {
		t.Fatal("invalid payload accepted")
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
		Parse(sampleDoc)
	}
}

func BenchmarkParseCommandSmall(b *testing.B) {
	payload, _ := json.Marshal(parseRequest{Source: sampleDoc})
	request := string(payload)
	b.SetBytes(int64(len(sampleDoc)))
	for b.Loop() {
		if _, err := parseCommand(request); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseLarge(b *testing.B) {
	doc := largeDocument()
	b.SetBytes(int64(len(doc)))
	for b.Loop() {
		Parse(doc)
	}
}

func BenchmarkParseCommandLarge(b *testing.B) {
	doc := largeDocument()
	payload, _ := json.Marshal(parseRequest{Source: doc})
	request := string(payload)
	b.SetBytes(int64(len(doc)))
	for b.Loop() {
		if _, err := parseCommand(request); err != nil {
			b.Fatal(err)
		}
	}
}
