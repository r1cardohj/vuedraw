package host

import (
	"testing"

	"github.com/r1cardohj/vuedraw/internal/ui"
)

func TestContentTallVirtualRangeUsesAncestorClip(t *testing.T) {
	scroll := &ui.Box{
		Node:   &ui.Node{ID: 1, Type: "scrollview", Style: ui.Style{OverflowY: "scroll"}},
		Y:      40,
		Height: 100,
	}
	list := &ui.Box{
		Node: &ui.Node{
			ID: 2, Type: "view", Layout: true,
			// RangeItemHeight is only a flag for content-tall; coalescing is ½ clip.
			RangeItemHeight: 50, RangeOverscan: 2,
		},
		Y:      40 - 220, // scrolled 220px into content
		Height: 5000,
		Parent: scroll,
	}
	scroll.Children = []*ui.Box{list}

	sig := nativeLayoutSignatureFor(list)
	if !sig.virtual {
		t.Fatal("expected virtual signature")
	}
	if sig.event.ClipTop != 40 || sig.event.ClipHeight != 100 {
		t.Fatalf("clip = %v/%v, want 40/100", sig.event.ClipTop, sig.event.ClipHeight)
	}
	// step = viewport/2 = 50; start = floor(220/50) = 4; end = floor(320/50) = 6
	if sig.start != 4 {
		t.Fatalf("start = %d, want 4", sig.start)
	}
	if sig.end != 6 {
		t.Fatalf("end = %d, want 6", sig.end)
	}

	moved := *list
	moved.Y = 40 - 230 // still same half-screen bucket
	next := nativeLayoutSignatureFor(&moved)
	if !sameNativeLayout(sig, next) {
		t.Fatal("pixel scroll within half-screen should be coalesced")
	}

	jumped := *list
	jumped.Y = 40 - 400
	far := nativeLayoutSignatureFor(&jumped)
	if sameNativeLayout(sig, far) {
		t.Fatal("crossing a half-screen step should emit layout")
	}
}
