package host

import (
	"encoding/json"
	"runtime"
	"strings"
	"testing"
)

func TestParseDialogOptions(t *testing.T) {
	opts, err := parseDialogOptions(`{"title":"Open","defaultPath":"/tmp/a.md","filters":[{"name":"Markdown","extensions":["md",".txt"]}],"multiple":true}`)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Title != "Open" || opts.DefaultPath != "/tmp/a.md" || !opts.Multiple {
		t.Fatalf("options = %+v", opts)
	}
	if len(opts.Filters) != 1 || opts.Filters[0].Name != "Markdown" {
		t.Fatalf("filters = %+v", opts.Filters)
	}
	empty, err := parseDialogOptions("null")
	if err != nil || empty.Title != "" {
		t.Fatalf("null options = %+v err=%v", empty, err)
	}
}

func TestEncodeDialogResultOmitsPathsWhenCanceled(t *testing.T) {
	encoded, err := encodeDialogResult(dialogResult{Canceled: true})
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(encoded), &raw); err != nil {
		t.Fatal(err)
	}
	if raw["canceled"] != true {
		t.Fatalf("encoded = %s", encoded)
	}
	if _, ok := raw["paths"]; ok {
		t.Fatalf("canceled result should omit paths: %s", encoded)
	}
}

func TestDialogDefaultPathHelpers(t *testing.T) {
	if got := dialogDefaultFileName("/tmp/note.md"); got != "note.md" {
		t.Fatalf("file name = %q", got)
	}
	if got := dialogDefaultDirectory("/tmp/note.md"); !strings.HasSuffix(got, "tmp") && got != "/tmp" && !strings.Contains(got, "tmp") {
		t.Fatalf("directory = %q", got)
	}
	if got := normalizeDialogExtensions([]string{".md", "*.txt", " ", "*"}); len(got) != 2 || got[0] != "md" || got[1] != "txt" {
		t.Fatalf("extensions = %#v", got)
	}
}

func TestDialogHandlersRejectInvalidJSON(t *testing.T) {
	app := &application{commands: nil}
	if _, err := app.handleDialogOpenFile("{"); err == nil {
		t.Fatal("expected invalid JSON error")
	}
}

func TestDialogUnsupportedPlatformMessage(t *testing.T) {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		t.Skip("platform implements dialogs")
	}
	app := &application{}
	_, err := nativeOpenFileDialog(app, dialogOptions{Title: "t"})
	if err == nil || !strings.Contains(err.Error(), "unavailable") {
		t.Fatalf("unsupported error = %v", err)
	}
}
