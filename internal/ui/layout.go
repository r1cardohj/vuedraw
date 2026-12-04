package ui

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/r1cardohj/vuedraw/internal/text"
)

type edges struct {
	top    float64
	right  float64
	bottom float64
	left   float64
}

func length(value any, available float64) (float64, bool) {
	switch value := value.(type) {
	case float64:
		return value, true
	case int:
		return float64(value), true
	case string:
		percent := strings.HasSuffix(value, "%")
		raw := strings.TrimSuffix(strings.TrimSuffix(value, "px"), "%")
		parsed, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return 0, false
		}
		if percent {
			return available * parsed / 100, true
		}
		return parsed, true
	default:
		return 0, false
	}
}

func edgesOf(style Style) edges {
	padding := 0.0
	if style.Padding != nil {
		padding = *style.Padding
	}
	result := edges{top: padding, right: padding, bottom: padding, left: padding}
	if style.PaddingTop != nil {
		result.top = *style.PaddingTop
	}
	if style.PaddingRight != nil {
		result.right = *style.PaddingRight
	}
	if style.PaddingBottom != nil {
		result.bottom = *style.PaddingBottom
	}
	if style.PaddingLeft != nil {
		result.left = *style.PaddingLeft
	}
	return result
}

func isText(node *Node) bool {
	return node.Type == "text" || node.Type == "button" || node.Type == "input" || node.Type == "textarea"
}

func isInputNode(node *Node) bool {
	return node.Type == "input" || node.Type == "textarea"
}

func elementText(node *Node) string {
	if node.Type == "input" || node.Type == "textarea" {
		if node.Value != "" {
			return node.Value
		}
		return node.Placeholder
	}
	return node.Text
}

func fontSize(style Style) float64 {
	if style.FontSize <= 0 {
		return 16
	}
	return style.FontSize
}

func fontWeight(style Style) any {
	if style.FontWeight == nil {
		return 400
	}
	return style.FontWeight
}

func (e *Engine) measureElement(node *Node, availableWidth, availableHeight float64) Size {
	style := node.Style
	edges := edgesOf(style)
	horizontal := edges.left + edges.right
	vertical := edges.top + edges.bottom
	contentWidth := 0.0
	contentHeight := 0.0
	if node.Type == "textarea" {
		contentWidth = math.Max(0, availableWidth-horizontal)
		if resolved, ok := length(style.Width, availableWidth); ok {
			contentWidth = math.Max(0, resolved-horizontal)
		}
		layout := e.measurer.Layout(elementText(node), contentWidth, fontSize(style), fontWeight(style), "", style.LineHeight)
		contentHeight = math.Max(float64(layout.Height), availableHeight-vertical)
		if style.LineHeight == 0 {
			contentHeight = math.Max(contentHeight, fontSize(style)*1.2)
		}
		if _, ok := length(style.Width, availableWidth); !ok {
			contentWidth = math.Min(contentWidth, float64(layout.Width))
		}
	} else if node.Type == "text" && style.Wrap {
		contentWidth = math.Max(0, availableWidth-horizontal)
		if resolved, ok := length(style.Width, availableWidth); ok {
			contentWidth = math.Max(0, resolved-horizontal)
		}
		layout := e.measurer.Layout(elementText(node), contentWidth, fontSize(style), fontWeight(style), node.Spans, style.LineHeight)
		contentHeight = float64(layout.Height)
		if style.LineHeight == 0 {
			contentHeight = math.Max(contentHeight, fontSize(style)*1.2)
		}
	} else if isText(node) {
		metrics := e.measurer.Measure(elementText(node), fontSize(style), fontWeight(style), style.LineHeight)
		contentWidth, contentHeight = metrics.Width, metrics.Height
	} else {
		sizes := make([]Size, len(node.Children))
		for index, child := range node.Children {
			sizes[index] = e.measureElement(child, availableWidth-horizontal, availableHeight-vertical)
		}
		totalGap := math.Max(0, float64(len(node.Children)-1)) * style.Gap
		if style.FlexDirection == "row" {
			for _, child := range sizes {
				contentWidth += child.Width
			}
			contentWidth += totalGap
			for _, child := range sizes {
				contentHeight = math.Max(contentHeight, child.Height)
			}
		} else {
			for _, child := range sizes {
				contentWidth = math.Max(contentWidth, child.Width)
				contentHeight += child.Height
			}
			contentHeight += totalGap
		}
	}
	width := contentWidth + horizontal
	height := contentHeight + vertical
	if resolved, ok := length(style.Width, availableWidth); ok {
		width = resolved
	}
	if resolved, ok := length(style.Height, availableHeight); ok {
		height = resolved
	}
	return Size{Width: width, Height: height}
}

func grow(style Style) float64 {
	if style.FlexGrow == nil {
		return 0
	}
	return math.Max(0, *style.FlexGrow)
}

func shrink(style Style) float64 {
	if style.FlexShrink == nil {
		return 1
	}
	return math.Max(0, *style.FlexShrink)
}

func scrollbarColor(progress float64) string {
	return fmt.Sprintf("#000000%02x", int(math.Round(89+51*progress)))
}

func (e *Engine) resolveScrollbar(box *Box) *Scrollbar {
	if box.Node.Style.OverflowY != "scroll" || box.MaxScrollY <= 0 {
		return nil
	}
	progress := 0.0
	if state := e.states[box.Node.ID]; state != nil {
		progress = state.visualProgress
	}
	width := math.Min(8, box.Width)
	hitWidth := math.Min(20, box.Width)
	thumbHeight := math.Min(box.Height, math.Max(20, box.Height*box.Height/(box.Height+box.MaxScrollY)))
	return &Scrollbar{
		X: box.X + box.Width - width, Y: box.Y, Width: width, Height: box.Height,
		HitX: box.X + box.Width - hitWidth, HitWidth: hitWidth,
		ThumbY: box.Y + (box.Height-thumbHeight)*box.ScrollTop/box.MaxScrollY, ThumbHeight: thumbHeight,
		Color: scrollbarColor(progress),
	}
}

func (e *Engine) layoutElement(node *Node, x, y, availableWidth, availableHeight float64, override *Size) *Box {
	style := node.Style
	measured := Size{}
	if override == nil {
		measured = e.measureElement(node, availableWidth, availableHeight)
	} else {
		measured = *override
	}
	edge := edgesOf(style)
	box := &Box{Node: node, X: x, Y: y, Width: measured.Width, Height: measured.Height}
	if isText(node) {
		return box
	}

	innerWidth := math.Max(0, box.Width-edge.left-edge.right)
	innerHeight := math.Max(0, box.Height-edge.top-edge.bottom)
	sizes := make([]Size, len(node.Children))
	for index, child := range node.Children {
		sizes[index] = e.measureElement(child, innerWidth, innerHeight)
	}
	gap := style.Gap
	isRow := style.FlexDirection == "row"
	occupiedMain := math.Max(0, float64(len(node.Children)-1)) * gap
	for _, child := range sizes {
		if isRow {
			occupiedMain += child.Width
		} else {
			occupiedMain += child.Height
		}
	}
	innerMain := innerHeight
	if isRow {
		innerMain = innerWidth
	}
	freeMain := math.Max(0, innerMain-occupiedMain)
	if occupiedMain > innerMain && !(style.OverflowY == "scroll" && !isRow) {
		weights := make([]float64, len(node.Children))
		totalWeight := 0.0
		for index, child := range node.Children {
			base := sizes[index].Height
			if isRow {
				base = sizes[index].Width
			}
			weights[index] = base * shrink(child.Style)
			totalWeight += weights[index]
		}
		overflow := occupiedMain - innerMain
		if totalWeight > 0 {
			for index := range sizes {
				base := sizes[index].Height
				if isRow {
					base = sizes[index].Width
				}
				value := math.Max(0, base-overflow*weights[index]/totalWeight)
				if isRow {
					sizes[index].Width = value
				} else {
					sizes[index].Height = value
				}
			}
			occupiedMain = math.Max(0, float64(len(node.Children)-1)) * gap
			for _, child := range sizes {
				if isRow {
					occupiedMain += child.Width
				} else {
					occupiedMain += child.Height
				}
			}
		}
		freeMain = math.Max(0, innerMain-occupiedMain)
	}
	totalGrow := 0.0
	for _, child := range node.Children {
		totalGrow += grow(child.Style)
	}
	if totalGrow > 0 && freeMain > 0 {
		for index, child := range node.Children {
			growth := freeMain * grow(child.Style) / totalGrow
			if isRow {
				sizes[index].Width += growth
			} else {
				sizes[index].Height += growth
			}
			occupiedMain += growth
		}
		freeMain = math.Max(0, innerMain-occupiedMain)
	}
	if style.OverflowY == "scroll" {
		contentHeight := occupiedMain
		if isRow {
			contentHeight = 0
			for _, child := range sizes {
				contentHeight = math.Max(contentHeight, child.Height)
			}
		}
		box.MaxScrollY = math.Max(0, contentHeight-innerHeight)
		box.ScrollTop = e.layoutScroll(node.ID, node.ScrollTop, box.MaxScrollY)
	}
	box.Scrollbar = e.resolveScrollbar(box)
	if isRow && style.AlignItems == "stretch" {
		for index := range sizes {
			sizes[index].Height = innerHeight
		}
	}
	justifyOffset := 0.0
	if style.JustifyContent == "center" {
		justifyOffset = freeMain / 2
	} else if style.JustifyContent == "flex-end" {
		justifyOffset = freeMain
	}
	mainOffset := justifyOffset
	for index, child := range node.Children {
		childSize := sizes[index]
		freeCross := innerWidth - childSize.Width
		if isRow {
			freeCross = innerHeight - childSize.Height
		}
		crossOffset := 0.0
		if style.AlignItems == "center" {
			crossOffset = freeCross / 2
		} else if style.AlignItems == "flex-end" {
			crossOffset = freeCross
		}
		childX := x + edge.left + crossOffset
		childY := y + edge.top + mainOffset - box.ScrollTop
		if isRow {
			childX = x + edge.left + mainOffset
			childY = y + edge.top + crossOffset - box.ScrollTop
		}
		childOverride := childSize
		childBox := e.layoutElement(child, childX, childY, innerWidth, innerHeight, &childOverride)
		childBox.Parent = box
		box.Children = append(box.Children, childBox)
		if isRow {
			mainOffset += childSize.Width + gap
		} else {
			mainOffset += childSize.Height + gap
		}
	}
	return box
}

func utf16ToRuneIndex(value string, units int) int {
	if units <= 0 {
		return 0
	}
	u, ri := 0, 0
	for _, char := range value {
		if u >= units {
			return ri
		}
		if char > 0xffff {
			u += 2
		} else {
			u++
		}
		ri++
	}
	return ri
}

func runeToUTF16Index(value string, runeIndex int) int {
	u, ri := 0, 0
	for _, char := range value {
		if ri >= runeIndex {
			break
		}
		if char > 0xffff {
			u += 2
		} else {
			u++
		}
		ri++
	}
	return u
}

func utf16Prefix(value string, offset int) string {
	if offset <= 0 {
		return ""
	}
	units := 0
	for index, char := range value {
		next := units + 1
		if char > 0xffff {
			next++
		}
		if next > offset {
			return value[:index]
		}
		units = next
		if units == offset {
			return value[:index+utf8.RuneLen(char)]
		}
	}
	return value
}

// TextPointerOffset returns the rune of a text box at (x, y), for hit
// testing spans of wrapped text.
func (e *Engine) TextPointerOffset(box *Box, x, y float64) (int, bool) {
	if box == nil || box.Node.Type != "text" {
		return 0, false
	}
	edge := edgesOf(box.Node.Style)
	width := math.Max(0, box.Width-edge.left-edge.right)
	layout := e.measurer.Layout(box.Node.Text, width, fontSize(box.Node.Style), fontWeight(box.Node.Style), box.Node.Spans, box.Node.Style.LineHeight)
	if len(layout.Lines) == 0 {
		return 0, false
	}
	return layout.IndexAt(float32(x-box.X-edge.left), float32(y-box.Y-edge.top)), true
}

func (e *Engine) textareaLayout(box *Box) *text.Layout {
	edge := edgesOf(box.Node.Style)
	width := math.Max(0, box.Width-edge.left-edge.right)
	return e.measurer.Layout(box.Node.Value, width, fontSize(box.Node.Style), fontWeight(box.Node.Style), "", box.Node.Style.LineHeight)
}

func (e *Engine) inputCaret(box *Box) Caret {
	edge := edgesOf(box.Node.Style)
	size := fontSize(box.Node.Style)
	if box.Node.Type == "textarea" {
		layout := e.textareaLayout(box)
		if len(layout.Lines) == 0 {
			return Caret{X: box.X + edge.left, Y: box.Y + edge.top, Height: size * 1.2, FontSize: size}
		}
		x, y, h := layout.Caret(utf16ToRuneIndex(box.Node.Value, box.Node.Cursor))
		return Caret{X: box.X + edge.left + float64(x), Y: box.Y + edge.top + float64(y), Height: float64(h), FontSize: size}
	}
	cursor := utf16Prefix(box.Node.Value, box.Node.Cursor)
	return Caret{
		X:        box.X + edge.left + e.measurer.Measure(cursor, size, fontWeight(box.Node.Style), box.Node.Style.LineHeight).Width,
		Y:        box.Y + edge.top,
		Height:   e.measurer.Measure(box.Node.Value, size, fontWeight(box.Node.Style), box.Node.Style.LineHeight).Height,
		FontSize: size,
	}
}

const inputCaretWidth = 2.0

type inputDisplay struct {
	text   string
	x      float64
	clip   ClipRect
	offset float64
}

func (e *Engine) inputDisplay(box *Box) inputDisplay {
	edge := edgesOf(box.Node.Style)
	contentWidth := math.Max(0, box.Width-edge.left-edge.right)
	clip := ClipRect{X: box.X + edge.left, Y: box.Y, Width: contentWidth, Height: box.Height}
	originX := box.X + edge.left
	full := elementText(box.Node)
	total := e.measurer.Measure(full, fontSize(box.Node.Style), fontWeight(box.Node.Style), box.Node.Style.LineHeight).Width
	if total <= contentWidth {
		return inputDisplay{text: full, x: originX, clip: clip}
	}
	cursor := utf16Prefix(box.Node.Value, box.Node.Cursor)
	caretWidth := e.measurer.Measure(cursor, fontSize(box.Node.Style), fontWeight(box.Node.Style), box.Node.Style.LineHeight).Width
	maxOffset := math.Max(0, total-contentWidth+inputCaretWidth)
	offset := math.Min(math.Max(caretWidth-contentWidth+inputCaretWidth, 0), maxOffset)
	if caretWidth < offset {
		offset = math.Max(0, caretWidth-inputCaretWidth)
	}
	accumulated := 0.0
	windowStart := 0.0
	start := -1
	end := 0
	runes := []rune(full)
	var boundaries text.Boundaries
	boundaries.Reset(runes)
	offsets := boundaries.GraphemeOffsets()
	bytePos := 0
	for k := 0; k+1 < len(offsets); k++ {
		cluster := string(runes[offsets[k]:offsets[k+1]])
		width := e.measurer.Measure(cluster, fontSize(box.Node.Style), fontWeight(box.Node.Style), box.Node.Style.LineHeight).Width
		if accumulated+width > offset && accumulated < offset+contentWidth {
			if start < 0 {
				start = bytePos
				windowStart = accumulated
			}
			end = bytePos + len(cluster)
		}
		accumulated += width
		bytePos += len(cluster)
		if accumulated >= offset+contentWidth {
			break
		}
	}
	text := ""
	if start >= 0 {
		text = full[start:end]
	}
	return inputDisplay{text: text, x: originX - (offset - windowStart), clip: clip, offset: offset}
}

func (e *Engine) textareaCommands(box *Box, focusedID int, parentClip *ClipRect, bg string) []Command {
	edge := edgesOf(box.Node.Style)
	size := fontSize(box.Node.Style)
	contentWidth := math.Max(0, box.Width-edge.left-edge.right)
	clip := ClipRect{
		X: box.X + edge.left, Y: box.Y + edge.top,
		Width: contentWidth, Height: math.Max(0, box.Height-edge.top-edge.bottom),
	}
	textClip := intersectClip(parentClip, clip)
	if textClip == nil {
		return nil
	}
	layout := e.textareaLayout(box)
	originX := box.X + edge.left
	originY := box.Y + edge.top
	var commands []Command
	focused := box.Node.ID == focusedID
	start := min(box.Node.SelectionStart, box.Node.SelectionEnd)
	end := max(box.Node.SelectionStart, box.Node.SelectionEnd)
	if focused && start != end {
		for _, rect := range layout.Selection(utf16ToRuneIndex(box.Node.Value, start), utf16ToRuneIndex(box.Node.Value, end)) {
			commands = append(commands, Command{Kind: "rect", X: originX + float64(rect.X), Y: originY + float64(rect.Y), Width: float64(rect.W), Height: float64(rect.H), Color: "#007aff66", Clip: textClip})
		}
	}
	textColor := box.Node.Style.Color
	if textColor == "" {
		textColor = "#111827"
	}
	if box.Node.Value == "" {
		textColor = "#9ca3af"
	}
	baseline := size
	if len(layout.Lines) > 0 {
		baseline = float64(layout.Lines[0].Baseline)
	}
	textBg := bg
	selBg := ""
	selStart, selEnd := 0, 0
	if start != end {
		selBg = selectionBackground(bg)
		selStart = utf16ToRuneIndex(box.Node.Value, start)
		selEnd = utf16ToRuneIndex(box.Node.Value, end)
	}
	commands = append(commands, Command{Kind: "text", Text: elementText(box.Node), X: originX, Y: originY + baseline, Width: contentWidth, Color: textColor, FontSize: size, FontWeight: fontWeight(box.Node.Style), LineHeight: box.Node.Style.LineHeight, Opaque: textBg != "", Background: textBg, SelectionBackground: selBg, SelStart: selStart, SelEnd: selEnd, Clip: textClip})
	if focused && start == end && e.caretVisible {
		caret := e.inputCaret(box)
		commands = append(commands, Command{Kind: "rect", X: caret.X, Y: caret.Y, Width: inputCaretWidth, Height: caret.Height, Color: "#007aff", Radius: 1, Clip: textClip})
	}
	return commands
}

func intersectClip(parent *ClipRect, clip ClipRect) *ClipRect {
	if parent == nil {
		return &clip
	}
	left := math.Max(parent.X, clip.X)
	top := math.Max(parent.Y, clip.Y)
	right := math.Min(parent.X+parent.Width, clip.X+clip.Width)
	bottom := math.Min(parent.Y+parent.Height, clip.Y+clip.Height)
	if right <= left || bottom <= top {
		return nil
	}
	return &ClipRect{X: left, Y: top, Width: right - left, Height: bottom - top}
}

func boxClip(box *Box) ClipRect {
	return ClipRect{X: box.X, Y: box.Y, Width: box.Width, Height: box.Height}
}

// cornerRadii resolves the per-corner radii of a style, falling back to
// its uniform BorderRadius: top-left, top-right, bottom-left, bottom-right.
func cornerRadii(style Style) [4]float64 {
	radii := [4]float64{style.BorderRadius, style.BorderRadius, style.BorderRadius, style.BorderRadius}
	for i, override := range []*float64{style.BorderTopLeftRadius, style.BorderTopRightRadius, style.BorderBottomLeftRadius, style.BorderBottomRightRadius} {
		if override != nil {
			radii[i] = *override
		}
	}
	return radii
}

// borderWidths resolves the per-edge border widths of a style, falling
// back to its uniform BorderWidth: top, right, bottom, left.
func borderWidths(style Style) [4]float64 {
	widths := [4]float64{style.BorderWidth, style.BorderWidth, style.BorderWidth, style.BorderWidth}
	for i, override := range []*float64{style.BorderTopWidth, style.BorderRightWidth, style.BorderBottomWidth, style.BorderLeftWidth} {
		if override != nil {
			widths[i] = *override
		}
	}
	return widths
}

func opaqueBackground(color string) bool {
	switch len(color) {
	case 7:
		return color[0] == '#'
	case 9:
		return color[0] == '#' && color[7:] == "ff"
	}
	return false
}

// selectionBackground blends the selection highlight over an opaque
// background, the color the selected glyphs land on.
func selectionBackground(bg string) string {
	if !opaqueBackground(bg) || len(bg) != 7 {
		return ""
	}
	const alpha = 0x66 / 255.0
	sel := [3]uint64{0x00, 0x7a, 0xff}
	var out [3]uint64
	for i := range out {
		base, err := strconv.ParseUint(bg[1+i*2:3+i*2], 16, 8)
		if err != nil {
			return ""
		}
		out[i] = uint64(math.Round(float64(base)*(1-alpha) + float64(sel[i])*alpha))
	}
	return fmt.Sprintf("#%02x%02x%02x", out[0], out[1], out[2])
}

// overlayBackground blends a "#rrggbbaa" overlay over an opaque background:
// the surface subpixel glyphs land on once the overlay rect is drawn.
func overlayBackground(bg, overlay string) string {
	if !opaqueBackground(bg) || len(bg) != 7 || len(overlay) != 9 {
		return bg
	}
	alpha, err := strconv.ParseUint(overlay[7:9], 16, 8)
	if err != nil {
		return bg
	}
	var out [3]uint64
	for i := range out {
		base, err := strconv.ParseUint(bg[1+i*2:3+i*2], 16, 8)
		if err != nil {
			return bg
		}
		over, err := strconv.ParseUint(overlay[1+i*2:3+i*2], 16, 8)
		if err != nil {
			return bg
		}
		out[i] = uint64(math.Round(float64(base)*(1-float64(alpha)/255) + float64(over)*float64(alpha)/255))
	}
	return fmt.Sprintf("#%02x%02x%02x", out[0], out[1], out[2])
}

func (e *Engine) commands(box *Box, focusedID int, parentClip *ClipRect, parentClipped bool, parentBg string) []Command {
	commands := []Command{}
	if parentClipped && parentClip == nil {
		return commands
	}
	style := box.Node.Style
	bg := parentBg
	if opaqueBackground(style.BackgroundColor) {
		bg = style.BackgroundColor
	}
	widths := borderWidths(style)
	bordered := style.BorderColor != "" && (widths[0] > 0 || widths[1] > 0 || widths[2] > 0 || widths[3] > 0)
	if style.BackgroundColor != "" || bordered {
		clip := parentClip
		if parentClipped {
			clip = intersectClip(parentClip, boxClip(box))
		}
		if !parentClipped || clip != nil {
			fill := style.BackgroundColor
			if fill == "" {
				fill = "#00000000"
			}
			commands = append(commands, Command{Kind: "rect", X: box.X, Y: box.Y, Width: box.Width, Height: box.Height, Color: fill, Radius: style.BorderRadius, Radii: cornerRadii(style), BorderWidth: style.BorderWidth, BorderColor: style.BorderColor, BorderWidths: widths, Clip: clip})
			if box.Node.Type == "button" {
				if overlay := e.buttonOverlay(box.Node.ID); overlay != "" {
					commands = append(commands, Command{Kind: "rect", X: box.X, Y: box.Y, Width: box.Width, Height: box.Height, Color: overlay, Radius: style.BorderRadius, Radii: cornerRadii(style), Clip: clip})
				}
			}
		}
	}
	if box.Node.Type == "textarea" {
		commands = append(commands, e.textareaCommands(box, focusedID, parentClip, bg)...)
	} else if isText(box.Node) {
		edge := edgesOf(style)
		size := fontSize(style)
		textColor := style.Color
		if textColor == "" {
			textColor = "#111827"
		}
		if box.Node.Type == "input" && box.Node.Value == "" {
			textColor = "#9ca3af"
		}
		display := inputDisplay{text: elementText(box.Node), x: box.X + edge.left, clip: boxClip(box)}
		if box.Node.Type == "input" {
			display = e.inputDisplay(box)
		}
		textWidth := 0.0
		baseline := box.Y + edge.top + size
		if box.Node.Type == "text" && style.Wrap {
			textWidth = math.Max(0, box.Width-edge.left-edge.right)
			layout := e.measurer.Layout(elementText(box.Node), textWidth, size, fontWeight(style), box.Node.Spans, style.LineHeight)
			if len(layout.Lines) > 0 {
				baseline = box.Y + edge.top + float64(layout.Lines[0].Baseline)
			}
		}
		textClip := intersectClip(parentClip, display.clip)
		if textClip != nil {
			focusedInput := box.Node.ID == focusedID && box.Node.Type == "input"
			selectionStart := min(box.Node.SelectionStart, box.Node.SelectionEnd)
			selectionEnd := max(box.Node.SelectionStart, box.Node.SelectionEnd)
			hasSelection := focusedInput && selectionStart != selectionEnd
			if hasSelection {
				start := e.measurer.Measure(utf16Prefix(box.Node.Value, selectionStart), size, fontWeight(style), style.LineHeight).Width
				end := e.measurer.Measure(utf16Prefix(box.Node.Value, selectionEnd), size, fontWeight(style), style.LineHeight).Width
				caret := e.inputCaret(box)
				commands = append(commands, Command{Kind: "rect", X: box.X + edge.left + start - display.offset, Y: caret.Y, Width: end - start, Height: caret.Height, Color: "#007aff66", Clip: textClip})
			}
			textBg := bg
			if overlay := e.buttonOverlay(box.Node.ID); overlay != "" {
				textBg = overlayBackground(textBg, overlay)
			}
			selBg := ""
			selStart, selEnd := 0, 0
			if hasSelection {
				selBg = selectionBackground(textBg)
				selStart = utf16ToRuneIndex(box.Node.Value, selectionStart)
				selEnd = utf16ToRuneIndex(box.Node.Value, selectionEnd)
			}
			hoverSpan := -1
		if box.Node.ID == e.hoverTextID && box.Node.Spans != "" {
			var ends []struct {
				End int `json:"end"`
			}
			if json.Unmarshal([]byte(box.Node.Spans), &ends) == nil {
				from := 0
				for k, sp := range ends {
					start := from
					from = max(sp.End, from)
					if e.hoverTextRune >= start && e.hoverTextRune < from {
						hoverSpan = k
						break
					}
				}
			}
		}
		commands = append(commands, Command{Kind: "text", Text: display.text, X: display.x, Y: baseline, Width: textWidth, Color: textColor, FontSize: size, FontWeight: fontWeight(style), LineHeight: style.LineHeight, Spans: box.Node.Spans, HoverSpan: hoverSpan, Opaque: textBg != "", Background: textBg, SelectionBackground: selBg, SelStart: selStart, SelEnd: selEnd, Clip: textClip})
			if focusedInput && !hasSelection && e.caretVisible {
				caret := e.inputCaret(box)
				commands = append(commands, Command{Kind: "rect", X: caret.X - display.offset, Y: caret.Y, Width: inputCaretWidth, Height: caret.Height, Color: "#007aff", Radius: 1, Clip: textClip})
			}
		}
	}
	if box.Node.Type == "image" && box.Node.Src != "" {
		clip := parentClip
		if parentClipped {
			clip = intersectClip(parentClip, boxClip(box))
		}
		if !parentClipped || clip != nil {
			commands = append(commands, Command{Kind: "image", Src: box.Node.Src, X: box.X, Y: box.Y, Width: box.Width, Height: box.Height, Radius: style.BorderRadius, Clip: clip})
		}
	}
	childClip := parentClip
	childClipped := parentClipped
	if style.OverflowY == "scroll" {
		childClip = intersectClip(parentClip, boxClip(box))
		childClipped = true
	}
	for _, child := range box.Children {
		commands = append(commands, e.commands(child, focusedID, childClip, childClipped, bg)...)
	}
	if box.Scrollbar != nil {
		bar := box.Scrollbar
		commands = append(commands, Command{Kind: "rect", X: bar.X, Y: bar.ThumbY, Width: bar.Width, Height: bar.ThumbHeight, Color: bar.Color, Radius: bar.Width / 2, Clip: parentClip})
	}
	return commands
}

func (e *Engine) Render(roots []*Node, focusedID int) Frame {
	e.syncCaret(roots, focusedID)
	e.roots = roots
	e.focusedID = focusedID
	boxes := make([]*Box, len(roots))
	seen := make(map[int]bool)
	for index, root := range roots {
		boxes[index] = e.layoutElement(root, 0, 0, e.viewport.Width, e.viewport.Height, nil)
		markSeen(root, seen)
	}
	e.prune(seen)
	e.boxes = boxes
	commands := []Command{}
	for _, box := range boxes {
		commands = append(commands, e.commands(box, focusedID, nil, false, "")...)
	}
	var caret *Caret
	if focusedID != 0 {
		if box := findBox(boxes, focusedID); box != nil && isInputNode(box.Node) {
			value := e.inputCaret(box)
			caret = &value
		}
	}
	return Frame{Viewport: e.viewport, Boxes: boxes, Commands: commands, Caret: caret}
}

func markSeen(node *Node, seen map[int]bool) {
	seen[node.ID] = true
	for _, child := range node.Children {
		markSeen(child, seen)
	}
}
