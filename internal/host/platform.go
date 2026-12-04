package host

type platformWindow interface {
	run() error
	invalidate()
}

func withComposition(renderer *renderer, composition string, frame renderFrame) renderFrame {
	caret := frame.Caret
	fontSize := caret.FontSize
	if fontSize <= 0 {
		fontSize = 16
	}
	runs := renderer.textRuns(composition, fontSize, 400)
	width, _, _ := measureRuns(runs)
	compositionWidth := float64(width) / 64
	augmented := frame
	augmented.Commands = append(append([]renderCommand{}, frame.Commands...),
		renderCommand{Kind: "rect", X: caret.X, Y: caret.Y, Width: compositionWidth, Height: caret.Height, Color: "#ffffff"},
		renderCommand{Kind: "text", Text: composition, X: caret.X, Y: caret.Y + fontSize, Color: "#111827", FontSize: fontSize, FontWeight: 400, Opaque: true, Background: "#ffffff"},
		renderCommand{Kind: "rect", X: caret.X, Y: caret.Y + caret.Height, Width: compositionWidth, Height: 2, Color: "#007aff"},
	)
	return augmented
}
