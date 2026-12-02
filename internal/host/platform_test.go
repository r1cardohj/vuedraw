package host

import "testing"

func TestWithCompositionUsesBlueUnderline(t *testing.T) {
	renderer, err := newRenderer()
	if err != nil {
		t.Fatal(err)
	}
	frame := withComposition(renderer, "ni'hao", renderFrame{
		Caret: &caretInfo{X: 10, Y: 20, Height: 24, FontSize: 16},
	})
	if len(frame.Commands) != 3 {
		t.Fatalf("composition commands = %d, want 3", len(frame.Commands))
	}
	underline := frame.Commands[2]
	if underline.Color != "#007aff" {
		t.Fatalf("underline color = %q, want #007aff", underline.Color)
	}
	if underline.Height != 2 || underline.Y != 44 {
		t.Fatalf("underline geometry = %+v", underline)
	}
}
