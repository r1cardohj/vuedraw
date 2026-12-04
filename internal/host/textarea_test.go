package host

import (
	"encoding/json"
	"testing"
)

func navigate(t *testing.T, renderer *renderer, value string, cursor int, action string, goalX float64, width float64) textareaNavigation {
	t.Helper()
	var result textareaNavigation
	if err := json.Unmarshal([]byte(renderer.textareaNavigate(value, cursor, action, goalX, width, 16, 400, 0)), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestTextareaNavigateVerticalGoalColumn(t *testing.T) {
	renderer, err := newRenderer()
	if err != nil {
		t.Fatal(err)
	}
	if renderer.native == nil {
		t.Skip("no native text engine available")
	}
	value := "hello\nworld"
	up := navigate(t, renderer, value, 8, "up", -1, 200)
	if up.Cursor >= 6 {
		t.Fatalf("up cursor = %d, want a position on the first line", up.Cursor)
	}
	if up.GoalX <= 0 {
		t.Fatalf("up goalX = %v, want > 0", up.GoalX)
	}
	down := navigate(t, renderer, value, up.Cursor, "down", up.GoalX, 200)
	if down.Cursor != 8 {
		t.Fatalf("down cursor = %d, want 8 (goal column restored)", down.Cursor)
	}
}

func TestTextareaNavigateLineAndDocumentEdges(t *testing.T) {
	renderer, err := newRenderer()
	if err != nil {
		t.Fatal(err)
	}
	if renderer.native == nil {
		t.Skip("no native text engine available")
	}
	value := "hello\nworld"
	for _, test := range []struct {
		cursor int
		action string
		want   int
	}{
		{2, "lineStart", 0},
		{2, "lineEnd", 5},
		{8, "lineStart", 6},
		{8, "lineEnd", 11},
		{8, "docStart", 0},
		{2, "docEnd", 11},
	} {
		if got := navigate(t, renderer, value, test.cursor, test.action, -1, 200); got.Cursor != test.want {
			t.Fatalf("%s from %d = %d, want %d", test.action, test.cursor, got.Cursor, test.want)
		}
	}
}

func TestTextareaNavigateSurrogates(t *testing.T) {
	renderer, err := newRenderer()
	if err != nil {
		t.Fatal(err)
	}
	if renderer.native == nil {
		t.Skip("no native text engine available")
	}
	value := "A😀B\nCD"
	if got := navigate(t, renderer, value, 3, "lineEnd", -1, 200); got.Cursor != 4 {
		t.Fatalf("lineEnd = %d, want 4", got.Cursor)
	}
	if got := navigate(t, renderer, value, 3, "down", -1, 200); got.Cursor != 7 {
		t.Fatalf("down = %d, want 7 (clamped to short line end)", got.Cursor)
	}
	if got := navigate(t, renderer, value, 0, "docEnd", -1, 200); got.Cursor != 7 {
		t.Fatalf("docEnd = %d, want 7", got.Cursor)
	}
}

func TestTextareaNavigateWrappedLines(t *testing.T) {
	renderer, err := newRenderer()
	if err != nil {
		t.Fatal(err)
	}
	if renderer.native == nil {
		t.Skip("no native text engine available")
	}
	value := "aaaa bbbb cccc dddd eeee ffff"
	layout := renderer.nativeLayout(value, 80, 16, 400, "", 0)
	if len(layout.Lines) < 2 {
		t.Fatalf("lines = %d, want >= 2 at width 80", len(layout.Lines))
	}
	down := navigate(t, renderer, value, 2, "down", -1, 80)
	if down.Cursor <= 2 {
		t.Fatalf("down cursor = %d, want > 2 (next visual line)", down.Cursor)
	}
	if down.Cursor > len(value) {
		t.Fatalf("down cursor = %d out of range", down.Cursor)
	}
}

func TestTextareaSelectionRectsMultiline(t *testing.T) {
	renderer, err := newRenderer()
	if err != nil {
		t.Fatal(err)
	}
	if renderer.native == nil {
		t.Skip("no native text engine available")
	}
	layout := renderer.nativeLayout("hello\nworld", 200, 16, 400, "", 0)
	rects := layout.Selection(2, 8)
	if len(rects) < 2 {
		t.Fatalf("selection rects = %d, want >= 2", len(rects))
	}
	if rects[0].Y == rects[1].Y {
		t.Fatal("selection rects on the same line")
	}
}
