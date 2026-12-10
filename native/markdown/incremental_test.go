package markdown

import (
	"encoding/json"
	"strings"
	"testing"
)

var incrementalDocs = map[string]string{
	"sample":               sampleDoc,
	"large":                largeDocument(),
	"loose list":           "- one\n\n- two\n\n- three\n",
	"nested list":          "- one\n  - nested\n\n    continuation\n\n- two\n",
	"ordered loose":        "1. one\n\n2. two\n\n3. three\n",
	"quote":                "> one\n\n> two\n\n> three\n",
	"indented code":        "    a\n\n    b\n\ntext\n",
	"fence with blanks":    "```\na\n\nb\n```\n\ntext\n",
	"table":                "| a | b |\n|---|---|\n| 1 | 2 |\n\ntext\n",
	"setext":               "title\n=====\n\ntext\n",
	"heading interruption": "para\n# heading\n\ntext\n",
	"paragraph into list":  "para\n- item\n- item\n",
	"html block":           "<div>\n\nhello\n</div>\n",
	"definitions":          "[docs]: /one\n\nuse [docs]\n",
	"tab indentation":      "-\titem\n\n\tcode\n",
	"empty":                "",
	"blank lines":          "\n\n\n",
	"thematic break":       "a\n\n---\n\nb\n",
	"crlf":                 "# Title\r\n\r\ntext\r\n",
}

func parseJSON(t *testing.T, source string) string {
	t.Helper()
	encoded, err := json.Marshal(Parse(source))
	if err != nil {
		t.Fatalf("marshal incremental parse: %v", err)
	}
	return string(encoded)
}

func fullJSON(t *testing.T, source string) string {
	t.Helper()
	encoded, err := json.Marshal(parseFull(source))
	if err != nil {
		t.Fatalf("marshal full parse: %v", err)
	}
	return string(encoded)
}

func assertSameParse(t *testing.T, source, context string) {
	t.Helper()
	got, want := parseJSON(t, source), fullJSON(t, source)
	if got != want {
		t.Fatalf("%s: incremental parse differs from full parse\nincremental: %s\nfull:        %s", context, got, want)
	}
}

func TestIncrementalMatchesFullParse(t *testing.T) {
	for name, doc := range incrementalDocs {
		t.Run(name, func(t *testing.T) {
			resetParseCache()
			assertSameParse(t, doc, "cold")
			// The second parse takes the same-source cache path.
			assertSameParse(t, doc, "cached")
		})
	}
}

func TestIncrementalEditsMatchFullParse(t *testing.T) {
	steps := []struct{ old, next string }{
		{"# Title", "# Title edited"},
		{"first\n2. second", "first edited\n2. second"},
		{"- item one", "- item one and a half\n- item extra"},
		{"| 1 | 2 |", "| 1 | 3 |"},
		{"~~gone~~", "~~gone~~ plus text"},
		{"\n\n1. first", "\n1. first"},
		{"```go", "```go extra"},
		{"A paragraph with", "A new paragraph first.\n\nA paragraph with"},
		{"\n\n---\n", "\n\n---\n\ntail\n"},
	}
	doc := sampleDoc
	resetParseCache()
	Parse(doc)
	for i, step := range steps {
		if !strings.Contains(doc, step.old) {
			t.Fatalf("step %d: %q is not in the document", i, step.old)
		}
		doc = strings.Replace(doc, step.old, step.next, 1)
		assertSameParse(t, doc, "step")
	}
}

func TestIncrementalReusesUnchangedChunks(t *testing.T) {
	doc := largeDocument()
	resetParseCache()
	Parse(doc)
	before := parsedGroups
	edited := strings.Replace(doc, "More prose with", "More prose edited with", 1)
	assertSameParse(t, edited, "edited large document")
	if delta := parsedGroups - before; delta != 1 {
		t.Fatalf("groups parsed after one edit = %d, want 1", delta)
	}
}

func TestIncrementalKeepsUnchangedBlockSignatures(t *testing.T) {
	resetParseCache()
	before := Parse("# A\n\none\n\ntwo\n")
	after := Parse("# A\n\none edited\n\ntwo\n")
	if before.Children[0].Signature != after.Children[0].Signature {
		t.Error("heading lost its signature")
	}
	if before.Children[1].Signature == after.Children[1].Signature {
		t.Error("edited paragraph kept its signature")
	}
	if before.Children[2].Signature != after.Children[2].Signature {
		t.Error("trailing paragraph lost its signature")
	}
}

func TestIncrementalAfterUnsafeDocument(t *testing.T) {
	resetParseCache()
	Parse("[docs]: /one\n\nuse [docs]\n")
	doc := "# Title\n\ntext\n\n- item\n"
	assertSameParse(t, doc, "after fallback")
	assertSameParse(t, doc, "after fallback, cached")
}

func TestIncrementalTransitionsToUnsafeAndBack(t *testing.T) {
	resetParseCache()
	assertSameParse(t, "# A\n\ntext\n", "safe")
	assertSameParse(t, "# A\n\ntext\n\n[docs]: /one\n\nuse [docs]\n", "definition added")
	assertSameParse(t, "# A\n\ntext edited\n", "definition removed")
}

// FuzzIncrementalMatchesFullParse checks the chunk split against a whole
// document parse on arbitrary sources. Run with -fuzz to explore beyond the
// seed corpus; the seeds run as an ordinary test.
func FuzzIncrementalMatchesFullParse(f *testing.F) {
	for _, doc := range incrementalDocs {
		f.Add(doc)
	}
	f.Fuzz(func(t *testing.T, source string) {
		resetParseCache()
		got, err := json.Marshal(Parse(source))
		if err != nil {
			t.Fatalf("marshal incremental parse: %v", err)
		}
		want, err := json.Marshal(parseFull(source))
		if err != nil {
			t.Fatalf("marshal full parse: %v", err)
		}
		if string(got) != string(want) {
			t.Fatalf("source %q:\nincremental: %s\nfull:        %s", source, got, want)
		}
	})
}
