package markdown

import (
	"encoding/json"
	"strconv"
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

func mustParseJSON(t *testing.T, source string) string {
	t.Helper()
	encoded, err := ParseJSON(source)
	if err != nil {
		t.Fatalf("ParseJSON: %v", err)
	}
	return string(encoded)
}

// jsonDifference locates the first differing byte so failures on a large
// document stay readable.
func jsonDifference(got, want string) string {
	at := 0
	for at < len(got) && at < len(want) && got[at] == want[at] {
		at++
	}
	window := func(value string) string {
		start := max(0, at-80)
		end := min(len(value), at+160)
		return value[start:end]
	}
	return "first difference at byte " + strconv.Itoa(at) +
		"\nincremental: " + window(got) +
		"\nfull:        " + window(want)
}

func TestParseJSONMatchesMarshal(t *testing.T) {
	for name, doc := range incrementalDocs {
		t.Run(name, func(t *testing.T) {
			want, err := json.Marshal(Parse(doc))
			if err != nil {
				t.Fatal(err)
			}
			resetParseCache()
			if got := mustParseJSON(t, doc); got != string(want) {
				t.Fatalf("cold JSON differs from json.Marshal(Parse)\n%s", jsonDifference(got, string(want)))
			}
			// The second request takes the cached document encoding.
			if got := mustParseJSON(t, doc); got != string(want) {
				t.Fatalf("cached JSON differs from json.Marshal(Parse)\n%s", jsonDifference(got, string(want)))
			}

			// An edit rebuilds the document from cached group encodings.
			edited := doc + "\nappended\n"
			wantEdited, err := json.Marshal(Parse(edited))
			if err != nil {
				t.Fatal(err)
			}
			resetParseCache()
			mustParseJSON(t, doc)
			if got := mustParseJSON(t, edited); got != string(wantEdited) {
				t.Fatalf("edited JSON differs from json.Marshal(Parse)\n%s", jsonDifference(got, string(wantEdited)))
			}
		})
	}
}

func TestParseJSONReusesGroupEncodings(t *testing.T) {
	doc := uniqueLargeDocument()
	resetParseCache()
	if _, err := ParseJSON(doc); err != nil {
		t.Fatal(err)
	}
	before := parseCache.byGroup
	parsedBefore := parsedGroups

	edited := strings.Replace(doc, "Paragraph 0 with", "Paragraph 0 edited with", 1)
	if _, err := ParseJSON(edited); err != nil {
		t.Fatal(err)
	}
	if delta := parsedGroups - parsedBefore; delta != 1 {
		t.Fatalf("groups parsed after one edit = %d, want 1", delta)
	}

	reused, changed := 0, 0
	for group, entry := range parseCache.byGroup {
		previous, ok := before[group]
		if !ok {
			changed++
			continue
		}
		if previous != entry {
			t.Fatalf("unchanged group was re-parsed or re-encoded: %q", group)
		}
		reused++
	}
	if changed != 1 {
		t.Fatalf("changed groups = %d, want 1", changed)
	}
	if reused == 0 {
		t.Fatal("no group encodings were reused")
	}
}

func TestParseCommandMatchesMarshal(t *testing.T) {
	payload, err := json.Marshal(map[string]string{"source": sampleDoc})
	if err != nil {
		t.Fatal(err)
	}
	resetParseCache()
	got, err := parseCommand(string(payload))
	if err != nil {
		t.Fatalf("parseCommand: %v", err)
	}
	want, err := json.Marshal(Parse(sampleDoc))
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Fatalf("parseCommand differs from json.Marshal(Parse)\n%s", jsonDifference(got, string(want)))
	}
}
