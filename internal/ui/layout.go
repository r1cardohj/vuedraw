package ui

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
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

func marginsOf(style Style) edges {
	margin := 0.0
	if style.Margin != nil {
		margin = *style.Margin
	}
	result := edges{top: margin, right: margin, bottom: margin, left: margin}
	if style.MarginTop != nil {
		result.top = *style.MarginTop
	}
	if style.MarginRight != nil {
		result.right = *style.MarginRight
	}
	if style.MarginBottom != nil {
		result.bottom = *style.MarginBottom
	}
	if style.MarginLeft != nil {
		result.left = *style.MarginLeft
	}
	return result
}

// clampSize applies min/max constraints; min wins over max, as in CSS.
func clampSize(style Style, size Size, availableWidth, availableHeight float64) Size {
	if value, ok := length(style.MaxWidth, availableWidth); ok {
		size.Width = math.Min(size.Width, math.Max(0, value))
	}
	if value, ok := length(style.MinWidth, availableWidth); ok {
		size.Width = math.Max(size.Width, math.Max(0, value))
	}
	if value, ok := length(style.MaxHeight, availableHeight); ok {
		size.Height = math.Min(size.Height, math.Max(0, value))
	}
	if value, ok := length(style.MinHeight, availableHeight); ok {
		size.Height = math.Max(size.Height, math.Max(0, value))
	}
	return size
}

func flowMainExtent(sizes []Size, margins []edges, gap float64, isRow bool) float64 {
	total := math.Max(0, float64(len(sizes)-1)) * gap
	for index, size := range sizes {
		if isRow {
			total += size.Width + margins[index].left + margins[index].right
		} else {
			total += size.Height + margins[index].top + margins[index].bottom
		}
	}
	return total
}

// flexResolve distributes free main-axis space by grow weights (or shrinks
// by base-size × shrink weights), freezing children whose min/max clamp
// binds and redistributing the remainder, as in CSS flex resolution.
func flexResolve(flow []*Node, sizes []Size, margins []edges, gap, innerMain, innerWidth, innerHeight float64, isRow, growing bool) {
	mainOf := func(size Size) float64 {
		if isRow {
			return size.Width
		}
		return size.Height
	}
	base := make([]Size, len(sizes))
	copy(base, sizes)
	frozen := make([]bool, len(flow))
	for {
		occupied := math.Max(0, float64(len(flow)-1)) * gap
		weights := make([]float64, len(flow))
		weightSum := 0.0
		for index, child := range flow {
			size := base[index]
			if frozen[index] {
				size = sizes[index]
			}
			if isRow {
				occupied += size.Width + margins[index].left + margins[index].right
			} else {
				occupied += size.Height + margins[index].top + margins[index].bottom
			}
			if !frozen[index] {
				if growing {
					weights[index] = grow(child.Style)
				} else {
					weights[index] = mainOf(base[index]) * shrink(child.Style)
				}
				weightSum += weights[index]
			}
		}
		free := innerMain - occupied
		if weightSum <= 0 || free == 0 || (free > 0) != growing {
			return
		}
		violation := false
		for index, child := range flow {
			if frozen[index] || weights[index] == 0 {
				continue
			}
			candidate := base[index]
			value := math.Max(0, mainOf(base[index])+free*weights[index]/weightSum)
			if isRow {
				candidate.Width = value
			} else {
				candidate.Height = value
			}
			clamped := clampSize(child.Style, candidate, innerWidth, innerHeight)
			if mainOf(clamped) != mainOf(candidate) {
				frozen[index] = true
				violation = true
			}
			sizes[index] = clamped
		}
		if !violation {
			return
		}
	}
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
		flowCount := 0
		for _, child := range node.Children {
			if child.Style.Position == "absolute" {
				continue
			}
			flowCount++
			margin := marginsOf(child.Style)
			size := e.measureElement(child, availableWidth-horizontal, availableHeight-vertical)
			width := size.Width + margin.left + margin.right
			height := size.Height + margin.top + margin.bottom
			if style.FlexDirection == "row" {
				contentWidth += width
				contentHeight = math.Max(contentHeight, height)
			} else {
				contentWidth = math.Max(contentWidth, width)
				contentHeight += height
			}
		}
		totalGap := math.Max(0, float64(flowCount-1)) * style.Gap
		if style.FlexDirection == "row" {
			contentWidth += totalGap
		} else {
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
	return clampSize(style, Size{Width: width, Height: height}, availableWidth, availableHeight)
}

func grow(style Style) float64 {
	if style.FlexGrow == nil {
		return 0
	}
	return math.Max(0, *style.FlexGrow)
}

// flexGrowZero distributes free main space by grow weights from a zero
// basis (CSS flex: 1 = 1 1 0%), so the content and percentage sizes of
// growing items cannot shift the split. Non-growing items keep their
// measured main size.
func flexGrowZero(flow []*Node, sizes []Size, margins []edges, gap, innerMain, innerWidth, innerHeight float64, isRow bool) {
	weights := make([]float64, len(flow))
	for index, child := range flow {
		weights[index] = grow(child.Style)
	}
	mainOf := func(s Size) float64 {
		if isRow {
			return s.Width
		}
		return s.Height
	}
	frozen := make([]bool, len(flow))
	for {
		occupied := math.Max(0, float64(len(flow)-1)) * gap
		weightSum := 0.0
		for index := range flow {
			if isRow {
				occupied += margins[index].left + margins[index].right
			} else {
				occupied += margins[index].top + margins[index].bottom
			}
			if weights[index] == 0 || frozen[index] {
				occupied += mainOf(sizes[index])
			} else {
				weightSum += weights[index]
			}
		}
		free := innerMain - occupied
		if weightSum <= 0 || free <= 0 {
			return
		}
		violation := false
		for index := range flow {
			if weights[index] == 0 || frozen[index] {
				continue
			}
			value := math.Max(0, free*weights[index]/weightSum)
			candidate := sizes[index]
			if isRow {
				candidate.Width = value
			} else {
				candidate.Height = value
			}
			clamped := clampSize(flow[index].Style, candidate, innerWidth, innerHeight)
			if mainOf(clamped) != value {
				frozen[index] = true
				sizes[index] = clamped
				violation = true
			} else {
				sizes[index] = candidate
			}
		}
		if !violation {
			return
		}
	}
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
	box := e.layoutElementInner(node, x, y, availableWidth, availableHeight, override)
	box.AvailW = availableWidth
	box.AvailH = availableHeight
	if st := e.dragStates[node.ID]; st != nil && (st.offsetX != 0 || st.offsetY != 0) {
		shiftBox(box, st.offsetX, st.offsetY)
	}
	return box
}

func (e *Engine) layoutElementInner(node *Node, x, y, availableWidth, availableHeight float64, override *Size) *Box {
	t := parseTransform(node.Style.Transform)
	t.tx += e.indeterminateOffset(node.ID, availableWidth)
	if t.sx != 1 || t.sy != 1 {
		base := Size{}
		if override != nil {
			base = *override
		} else {
			base = e.measureElement(node, availableWidth, availableHeight)
		}
		scaled := scaleNode(node, t.sx, t.sy)
		scaled.Style.Transform = ""
		scaled.Style.Indeterminate = false
		scaledOverride := Size{Width: base.Width * t.sx, Height: base.Height * t.sy}
		prevSX, prevSY := e.worldSX, e.worldSY
		e.worldSX *= t.sx
		e.worldSY *= t.sy
		box := e.layoutElement(scaled, x, y, availableWidth*t.sx, availableHeight*t.sy, &scaledOverride)
		e.worldSX, e.worldSY = prevSX, prevSY
		shiftBox(box, (base.Width-box.Width)/2+t.tx, (base.Height-box.Height)/2+t.ty)
		return box
	}
	box := e.layoutBox(node, x, y, availableWidth, availableHeight, override)
	if t.tx != 0 || t.ty != 0 {
		shiftBox(box, t.tx, t.ty)
	}
	return box
}

func (e *Engine) layoutBox(node *Node, x, y, availableWidth, availableHeight float64, override *Size) *Box {
	style := node.Style
	measured := Size{}
	if override == nil {
		measured = e.measureElement(node, availableWidth, availableHeight)
	} else {
		measured = *override
	}
	edge := edgesOf(style)
	box := &Box{Node: node, X: x, Y: y, Width: measured.Width, Height: measured.Height, SX: e.worldSX, SY: e.worldSY}
	if isText(node) {
		return box
	}

	innerWidth := math.Max(0, box.Width-edge.left-edge.right)
	innerHeight := math.Max(0, box.Height-edge.top-edge.bottom)
	var flow, absolute []*Node
	for _, child := range node.Children {
		if child.Style.Position == "absolute" {
			absolute = append(absolute, child)
		} else {
			flow = append(flow, child)
		}
	}
	sizes := make([]Size, len(flow))
	margins := make([]edges, len(flow))
	for index, child := range flow {
		sizes[index] = e.measureElement(child, innerWidth, innerHeight)
		margins[index] = marginsOf(child.Style)
	}
	gap := style.Gap
	isRow := style.FlexDirection == "row"
	basis := make([]Size, len(flow))
	copy(basis, sizes)
	for index, child := range flow {
		if grow(child.Style) > 0 {
			if isRow {
				basis[index].Width = 0
			} else {
				basis[index].Height = 0
			}
		}
	}
	occupiedMain := flowMainExtent(basis, margins, gap, isRow)
	innerMain := innerHeight
	if isRow {
		innerMain = innerWidth
	}
	if style.OverflowY == "scroll" && !isRow {
		occupiedContent := flowMainExtent(sizes, margins, gap, isRow)
		if occupiedContent < innerMain {
			flexResolve(flow, sizes, margins, gap, innerMain, innerWidth, innerHeight, isRow, true)
		}
		occupiedMain = flowMainExtent(sizes, margins, gap, isRow)
	} else {
		if occupiedMain > innerMain {
			flexResolve(flow, basis, margins, gap, innerMain, innerWidth, innerHeight, isRow, false)
			copy(sizes, basis)
			occupiedMain = flowMainExtent(basis, margins, gap, isRow)
		}
		flexGrowZero(flow, sizes, margins, gap, innerMain, innerWidth, innerHeight, isRow)
		occupiedMain = flowMainExtent(sizes, margins, gap, isRow)
	}
	freeMain := math.Max(0, innerMain-occupiedMain)
	if style.OverflowY == "scroll" {
		contentHeight := occupiedMain
		if isRow {
			contentHeight = 0
			for index, child := range sizes {
				contentHeight = math.Max(contentHeight, child.Height+margins[index].top+margins[index].bottom)
			}
		}
		box.MaxScrollY = math.Max(0, contentHeight-innerHeight)
		box.ScrollTop = e.layoutScroll(node.ID, node.ScrollTop, box.MaxScrollY, node.Style.ScrollBehavior == "smooth" && !e.reduceMotion)
	}
	box.Scrollbar = e.resolveScrollbar(box)
	if isRow && style.AlignItems == "stretch" {
		for index := range sizes {
			sizes[index].Height = math.Max(0, innerHeight-margins[index].top-margins[index].bottom)
		}
	} else if !isRow && style.AlignItems == "stretch" {
		for index := range sizes {
			sizes[index].Width = math.Max(0, innerWidth-margins[index].left-margins[index].right)
		}
	}
	justifyOffset := 0.0
	if style.JustifyContent == "center" {
		justifyOffset = freeMain / 2
	} else if style.JustifyContent == "flex-end" {
		justifyOffset = freeMain
	}
	mainOffset := justifyOffset
	for index, child := range flow {
		childSize := sizes[index]
		margin := margins[index]
		freeCross := innerWidth - childSize.Width - margin.left - margin.right
		if isRow {
			freeCross = innerHeight - childSize.Height - margin.top - margin.bottom
		}
		crossOffset := 0.0
		if style.AlignItems == "center" {
			crossOffset = freeCross / 2
		} else if style.AlignItems == "flex-end" {
			crossOffset = freeCross
		}
		childX := x + edge.left + crossOffset + margin.left
		childY := y + edge.top + mainOffset + margin.top - box.ScrollTop
		if isRow {
			childX = x + edge.left + mainOffset + margin.left
			childY = y + edge.top + crossOffset + margin.top - box.ScrollTop
		}
		childOverride := childSize
		childBox := e.layoutElement(child, childX, childY, innerWidth, innerHeight, &childOverride)
		childBox.Parent = box
		box.Children = append(box.Children, childBox)
		if isRow {
			mainOffset += childSize.Width + margin.left + margin.right + gap
		} else {
			mainOffset += childSize.Height + margin.top + margin.bottom + gap
		}
	}
	for _, child := range absolute {
		childBox := e.layoutAbsolute(child, box, innerWidth, innerHeight)
		childBox.Parent = box
		box.Children = append(box.Children, childBox)
	}
	sort.SliceStable(box.Children, func(i, j int) bool {
		return box.Children[i].Node.Style.ZIndex < box.Children[j].Node.Style.ZIndex
	})
	return box
}

// layoutAbsolute positions an out-of-flow child against its parent's
// padding box. With no insets it lands at the padding-box origin.
func (e *Engine) layoutAbsolute(node *Node, parent *Box, innerWidth, innerHeight float64) *Box {
	style := node.Style
	edge := edgesOf(parent.Node.Style)
	margin := marginsOf(style)
	left, hasLeft := length(style.Left, innerWidth)
	if !hasLeft {
		left, hasLeft = length(style.Inset, innerWidth)
	}
	right, hasRight := length(style.Right, innerWidth)
	if !hasRight {
		right, hasRight = length(style.Inset, innerWidth)
	}
	top, hasTop := length(style.Top, innerHeight)
	if !hasTop {
		top, hasTop = length(style.Inset, innerHeight)
	}
	bottom, hasBottom := length(style.Bottom, innerHeight)
	if !hasBottom {
		bottom, hasBottom = length(style.Inset, innerHeight)
	}
	size := e.measureElement(node, innerWidth, innerHeight)
	if _, explicit := length(style.Width, innerWidth); !explicit && hasLeft && hasRight {
		size.Width = math.Max(0, innerWidth-left-right-margin.left-margin.right)
	}
	if _, explicit := length(style.Height, innerHeight); !explicit && hasTop && hasBottom {
		size.Height = math.Max(0, innerHeight-top-bottom-margin.top-margin.bottom)
	}
	size = clampSize(style, size, innerWidth, innerHeight)
	x := parent.X + edge.left + margin.left
	if hasLeft {
		x += left
	} else if hasRight {
		x = parent.X + edge.left + innerWidth - right - size.Width - margin.right
	}
	y := parent.Y + edge.top + margin.top - parent.ScrollTop
	if hasTop {
		y += top
	} else if hasBottom {
		y = parent.Y + edge.top + innerHeight - bottom - size.Height - margin.bottom - parent.ScrollTop
	}
	return e.layoutElement(node, x, y, innerWidth, innerHeight, &size)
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

func (e *Engine) textareaCommands(box *Box, focusedID int, parentClip *ClipRect, bg string, opacity float64) []Command {
	owner := box.Node.ID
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
			commands = append(commands, Command{Owner: owner, Kind: "rect", X: originX + float64(rect.X), Y: originY + float64(rect.Y), Width: float64(rect.W), Height: float64(rect.H), Color: withOpacity("#007aff66", opacity), Clip: textClip})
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
	commands = append(commands, Command{Owner: owner, Kind: "text", Text: elementText(box.Node), X: originX, Y: originY + baseline, Width: contentWidth, Color: withOpacity(textColor, opacity), FontSize: size, FontWeight: fontWeight(box.Node.Style), LineHeight: box.Node.Style.LineHeight, Opaque: textBg != "" && opacity >= 1, Background: textBg, SelectionBackground: selBg, SelStart: selStart, SelEnd: selEnd, Clip: textClip})
	if focused && start == end && e.caretVisible {
		caret := e.inputCaret(box)
		commands = append(commands, Command{Owner: owner, Kind: "rect", X: caret.X, Y: caret.Y, Width: inputCaretWidth, Height: caret.Height, Color: withOpacity("#007aff", opacity), Radius: 1, Clip: textClip})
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

// withOpacity multiplies a color's alpha channel, the per-command carrier
// of Style.Opacity. Accepts #rgb, #rrggbb and #rrggbbaa.
func withOpacity(color string, opacity float64) string {
	if opacity >= 1 || color == "" {
		return color
	}
	value := strings.TrimPrefix(color, "#")
	switch len(value) {
	case 3, 4:
		expanded := make([]byte, 0, len(value)*2)
		for index := 0; index < len(value); index++ {
			expanded = append(expanded, value[index], value[index])
		}
		value = string(expanded)
	}
	if len(value) != 6 && len(value) != 8 {
		return color
	}
	number, err := strconv.ParseUint(value, 16, 32)
	if err != nil {
		return color
	}
	alpha := 255.0
	if len(value) == 8 {
		alpha = float64(number & 0xff)
		number >>= 8
	}
	alpha *= math.Max(0, opacity)
	return fmt.Sprintf("#%06x%02x", number, int(math.Round(alpha)))
}

func (e *Engine) commands(box *Box, focusedID int, parentClip *ClipRect, parentClipped bool, parentBg string, opacity float64) []Command {
	owner := box.Node.ID
	if st := e.dragStates[box.Node.ID]; st != nil && (st.pressed || st.active || st.settling || st.offsetX != 0 || st.offsetY != 0) {
		parentClip = nil
		parentClipped = false
	}
	commands := []Command{}
	if parentClipped && parentClip == nil {
		return commands
	}
	style := box.Node.Style
	if style.Opacity != nil {
		opacity *= math.Max(0, math.Min(1, *style.Opacity))
	}
	bg := parentBg
	if opaqueBackground(style.BackgroundColor) {
		bg = style.BackgroundColor
		if len(bg) == 9 {
			bg = bg[:7]
		}
	} else {
		// Subpixel glyphs blend against the surface color: compose translucent
		// layers over the nearest opaque ancestor instead of skipping them.
		bg = overlayBackground(bg, style.BackgroundColor)
	}
	widths := borderWidths(style)
	bordered := style.BorderColor != "" && (widths[0] > 0 || widths[1] > 0 || widths[2] > 0 || widths[3] > 0)
	shadows := parseBoxShadow(style.BoxShadow)
	if style.BackgroundColor != "" || bordered || len(shadows) > 0 {
		clip := parentClip
		if parentClipped {
			clip = intersectClip(parentClip, boxClip(box))
		}
		if !parentClipped || clip != nil {
			for _, s := range shadows {
				commands = append(commands, Command{Owner: owner, Kind: "shadow", X: box.X, Y: box.Y, Width: box.Width, Height: box.Height, Color: withOpacity(s.Color, opacity), Radius: style.BorderRadius, Radii: cornerRadii(style), Shadow: [4]float64{s.OffsetX, s.OffsetY, s.Blur, s.Spread}, Clip: clip})
			}
			if style.BackgroundColor != "" || bordered {
				fill := style.BackgroundColor
				if fill == "" {
					fill = "#00000000"
				}
				commands = append(commands, Command{Owner: owner, Kind: "rect", X: box.X, Y: box.Y, Width: box.Width, Height: box.Height, Color: withOpacity(fill, opacity), Radius: style.BorderRadius, Radii: cornerRadii(style), BorderWidth: style.BorderWidth, BorderColor: withOpacity(style.BorderColor, opacity), BorderWidths: widths, Clip: clip})
				if box.Node.Type == "button" {
					if overlay := e.buttonOverlay(box.Node.ID); overlay != "" {
						commands = append(commands, Command{Owner: owner, Kind: "rect", X: box.X, Y: box.Y, Width: box.Width, Height: box.Height, Color: withOpacity(overlay, opacity), Radius: style.BorderRadius, Radii: cornerRadii(style), Clip: clip})
					}
				}
			}
		}
	}
	if box.Node.Type == "textarea" {
		commands = append(commands, e.textareaCommands(box, focusedID, parentClip, bg, opacity)...)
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
		var textLayout *text.Layout
		textSelected := box.Node.Type == "text" && box.Node.SelectionStart != box.Node.SelectionEnd
		// Still layout when only textSelected so selection rects have ranges,
		// but keep fontSize as Y unless wrap/selectable already used layout
		// baseline — otherwise drag-select jumps ~0.2×size upward.
		if box.Node.Type == "text" && (style.Wrap || selectionEnabled(box.Node) || textSelected) {
			textWidth = math.Max(0, box.Width-edge.left-edge.right)
			textLayout = e.measurer.Layout(elementText(box.Node), textWidth, size, fontWeight(style), box.Node.Spans, style.LineHeight)
			if len(textLayout.Lines) > 0 && (style.Wrap || selectionEnabled(box.Node)) {
				baseline = box.Y + edge.top + float64(textLayout.Lines[0].Baseline)
			}
		}
		textClip := intersectClip(parentClip, display.clip)
		if textClip != nil {
			focusedInput := box.Node.ID == focusedID && box.Node.Type == "input"
			selectableText := box.Node.Type == "text" && (selectionEnabled(box.Node) || textSelected)
			selectionStart := min(box.Node.SelectionStart, box.Node.SelectionEnd)
			selectionEnd := max(box.Node.SelectionStart, box.Node.SelectionEnd)
			hasSelection := (focusedInput || selectableText) && selectionStart != selectionEnd
			if hasSelection {
				if selectableText && textLayout != nil {
					for _, rect := range textLayout.Selection(selectionStart, selectionEnd) {
						commands = append(commands, Command{Owner: owner, Kind: "rect", X: display.x + float64(rect.X), Y: box.Y + edge.top + float64(rect.Y), Width: float64(rect.W), Height: float64(rect.H), Color: withOpacity("#007aff66", opacity), Clip: textClip})
					}
				} else if focusedInput {
					start := e.measurer.Measure(utf16Prefix(box.Node.Value, selectionStart), size, fontWeight(style), style.LineHeight).Width
					end := e.measurer.Measure(utf16Prefix(box.Node.Value, selectionEnd), size, fontWeight(style), style.LineHeight).Width
					caret := e.inputCaret(box)
					commands = append(commands, Command{Owner: owner, Kind: "rect", X: box.X + edge.left + start - display.offset, Y: caret.Y, Width: end - start, Height: caret.Height, Color: withOpacity("#007aff66", opacity), Clip: textClip})
				}
			}
			textBg := bg
			if overlay := e.buttonOverlay(box.Node.ID); overlay != "" {
				textBg = overlayBackground(textBg, overlay)
			}
			selBg := ""
			selStart, selEnd := 0, 0
			if hasSelection {
				selBg = selectionBackground(textBg)
				if selectableText {
					selStart, selEnd = selectionStart, selectionEnd
				} else {
					selStart = utf16ToRuneIndex(box.Node.Value, selectionStart)
					selEnd = utf16ToRuneIndex(box.Node.Value, selectionEnd)
				}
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
			commands = append(commands, Command{Owner: owner, Kind: "text", Text: display.text, X: display.x, Y: baseline, Width: textWidth, Color: withOpacity(textColor, opacity), FontSize: size, FontWeight: fontWeight(style), LineHeight: style.LineHeight, Spans: box.Node.Spans, HoverSpan: hoverSpan, Opaque: textBg != "" && opacity >= 1, Background: textBg, SelectionBackground: selBg, SelStart: selStart, SelEnd: selEnd, Clip: textClip})
			if focusedInput && !hasSelection && e.caretVisible {
				caret := e.inputCaret(box)
				commands = append(commands, Command{Owner: owner, Kind: "rect", X: caret.X - display.offset, Y: caret.Y, Width: inputCaretWidth, Height: caret.Height, Color: withOpacity("#007aff", opacity), Radius: 1, Clip: textClip})
			}
		}
	}
	if box.Node.Type == "image" && box.Node.Src != "" {
		clip := parentClip
		if parentClipped {
			clip = intersectClip(parentClip, boxClip(box))
		}
		if !parentClipped || clip != nil {
			commands = append(commands, Command{Owner: owner, Kind: "image", Src: box.Node.Src, X: box.X, Y: box.Y, Width: box.Width, Height: box.Height, Radius: style.BorderRadius, Color: withOpacity("#ffffff", opacity), Clip: clip})
		}
	}
	if box.Node.Type == "icon" && box.Node.Src != "" {
		clip := parentClip
		if parentClipped {
			clip = intersectClip(parentClip, boxClip(box))
		}
		if !parentClipped || clip != nil {
			iconColor := style.Color
			if iconColor == "" {
				iconColor = "#374151"
			}
			commands = append(commands, Command{Owner: owner, Kind: "icon", Src: box.Node.Src, X: box.X, Y: box.Y, Width: box.Width, Height: box.Height, Color: withOpacity(iconColor, opacity), Clip: clip})
		}
	}
	if box.Node.Type == "canvas" && box.Node.Canvas != "" {
		clip := parentClip
		if parentClipped {
			clip = intersectClip(parentClip, boxClip(box))
		}
		if !parentClipped || clip != nil {
			commands = append(commands, Command{Owner: owner, Kind: "canvas", Canvas: box.Node.Canvas, X: box.X, Y: box.Y, Width: box.Width, Height: box.Height, Color: withOpacity("#ffffff", opacity), Clip: clip})
		}
	}
	childClip := parentClip
	childClipped := parentClipped
	if style.OverflowY == "scroll" || style.OverflowY == "hidden" {
		childClip = intersectClip(parentClip, boxClip(box))
		childClipped = true
	}
	for _, child := range box.Children {
		commands = append(commands, e.commands(child, focusedID, childClip, childClipped, bg, opacity)...)
	}
	if box.Node.ID == e.focusVisibleID {
		commands = append(commands, Command{
			Owner: owner, Kind: "rect", X: box.X - 2, Y: box.Y - 2, Width: box.Width + 4, Height: box.Height + 4,
			Color: "#00000000", Radius: style.BorderRadius + 2,
			BorderWidth: 2, BorderWidths: [4]float64{2, 2, 2, 2}, BorderColor: withOpacity("#2563eb", opacity), Clip: parentClip,
		})
	}
	if box.Scrollbar != nil {
		bar := box.Scrollbar
		commands = append(commands, Command{Owner: owner, Kind: "rect", X: bar.X, Y: bar.ThumbY, Width: bar.Width, Height: bar.ThumbHeight, Color: withOpacity(bar.Color, opacity), Radius: bar.Width / 2, Clip: parentClip})
	}
	return commands
}

func (e *Engine) Render(roots []*Node, focusedID int) Frame {
	previousFocusedID := e.focusedID
	e.syncCaret(roots, focusedID)
	e.roots = roots
	e.focusedID = focusedID
	for _, root := range roots {
		e.syncTransitions(root)
	}
	boxes := make([]*Box, len(roots))
	seen := make(map[int]bool)
	for index, root := range roots {
		margin := marginsOf(root.Style)
		boxes[index] = e.layoutElement(e.transitionNode(root), margin.left, margin.top, e.viewport.Width, e.viewport.Height, nil)
		markSeen(root, seen)
	}
	sort.SliceStable(boxes, func(i, j int) bool {
		return boxes[i].Node.Style.ZIndex < boxes[j].Node.Style.ZIndex
	})
	e.prune(seen)
	e.boxes = boxes
	e.reattach(boxes)
	if previousFocusedID != focusedID && e.revealFocus(boxes, focusedID) {
		for index, root := range roots {
			margin := marginsOf(root.Style)
			boxes[index] = e.layoutElement(e.transitionNode(root), margin.left, margin.top, e.viewport.Width, e.viewport.Height, nil)
		}
		e.boxes = boxes
		e.reattach(boxes)
	}
	commands := []Command{}
	for _, box := range boxes {
		commands = append(commands, e.commands(box, focusedID, nil, false, "", 1)...)
	}
	var caret *Caret
	if focusedID != 0 {
		if box := findBox(boxes, focusedID); box != nil && isInputNode(box.Node) {
			value := e.inputCaret(box)
			caret = &value
		}
	}
	e.lastBoxes = boxes
	e.lastCommands = commands
	e.lastCaret = caret
	e.laidOutViewport = e.viewport
	for _, st := range e.dragStates {
		st.appliedX, st.appliedY = st.offsetX, st.offsetY
	}
	return Frame{Viewport: e.viewport, Boxes: boxes, Commands: commands, Caret: caret}
}

// RenderPaint rebuilds the display list from the previous boxes without
// re-running layout. It falls back to Render when the viewport changed,
// the retained box tree no longer matches roots, or an animation is in flight.
func (e *Engine) RenderPaint(roots []*Node, focusedID int) Frame {
	if e.viewport != e.laidOutViewport || !e.paintTopologyMatches(roots) {
		return e.Render(roots, focusedID)
	}
	previousFocusedID := e.focusedID
	e.syncCaret(roots, focusedID)
	e.roots = roots
	e.focusedID = focusedID
	hadIndeterminate := len(e.indeterminate) > 0
	for _, root := range roots {
		e.syncTransitions(root)
	}
	if hadIndeterminate || e.transitionsInFlight() {
		return e.Render(roots, focusedID)
	}
	boxes := e.lastBoxes
	if previousFocusedID != focusedID && e.revealFocus(boxes, focusedID) {
		return e.Render(roots, focusedID)
	}
	seen := make(map[int]bool)
	for _, root := range roots {
		markSeen(root, seen)
	}
	e.prune(seen)
	e.boxes = boxes
	e.reattach(boxes)
	commands := []Command{}
	for _, box := range boxes {
		commands = append(commands, e.commands(box, focusedID, nil, false, "", 1)...)
	}
	var caret *Caret
	if focusedID != 0 {
		if box := findBox(boxes, focusedID); box != nil && isInputNode(box.Node) {
			value := e.inputCaret(box)
			caret = &value
		}
	}
	e.lastBoxes = boxes
	e.lastCommands = commands
	e.lastCaret = caret
	return Frame{Viewport: e.viewport, Boxes: boxes, Commands: commands, Caret: caret}
}

func (e *Engine) transitionsInFlight() bool {
	if len(e.indeterminate) > 0 {
		return true
	}
	for _, state := range e.transitions {
		if state.inFlight() {
			return true
		}
	}
	return false
}

func concreteLength(value any) (float64, bool) {
	switch value := value.(type) {
	case float64:
		return value, true
	case int:
		return float64(value), true
	case string:
		if strings.HasSuffix(value, "%") {
			return 0, false
		}
		raw := strings.TrimSuffix(value, "px")
		parsed, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return 0, false
		}
		return parsed, true
	default:
		return 0, false
	}
}

func isLayoutBoundary(box *Box) bool {
	if box == nil || box.Node == nil {
		return false
	}
	style := box.Node.Style
	if _, okW := concreteLength(style.Width); okW {
		if _, okH := concreteLength(style.Height); okH {
			return true
		}
	}
	return style.OverflowY == "scroll" && box.Width > 0 && box.Height > 0
}

func boundarySelfStable(box *Box) bool {
	if box == nil || box.Node == nil {
		return false
	}
	style := box.Node.Style
	if w, ok := concreteLength(style.Width); ok {
		if h, ok := concreteLength(style.Height); ok {
			return w == box.Width && h == box.Height
		}
	}
	if style.OverflowY == "scroll" {
		if w, ok := concreteLength(style.Width); ok && w != box.Width {
			return false
		}
		if h, ok := concreteLength(style.Height); ok && h != box.Height {
			return false
		}
		return true
	}
	return false
}

func (e *Engine) attachNodesToBoxes(roots []*Node) map[int]*Box {
	index := make(map[int]*Box)
	var walkBox func(*Box)
	walkBox = func(box *Box) {
		if box == nil || box.Node == nil {
			return
		}
		index[box.Node.ID] = box
		for _, child := range box.Children {
			walkBox(child)
		}
	}
	for _, box := range e.lastBoxes {
		walkBox(box)
	}
	var walkNode func(*Node)
	walkNode = func(node *Node) {
		if box := index[node.ID]; box != nil {
			box.Node = node
		}
		for _, child := range node.Children {
			walkNode(child)
		}
	}
	for _, root := range roots {
		walkNode(root)
	}
	return index
}

func findLayoutBoundary(dirty *Box) *Box {
	for current := dirty; current != nil; current = current.Parent {
		if current.Parent == nil {
			return nil
		}
		if isLayoutBoundary(current) && boundarySelfStable(current) {
			return current
		}
	}
	return nil
}

func replaceLaidOutBox(roots []*Box, old, next *Box) []*Box {
	if old == nil || next == nil {
		return roots
	}
	if old.Parent == nil {
		for index, box := range roots {
			if box == old {
				next.Parent = nil
				roots[index] = next
				return roots
			}
		}
		return roots
	}
	parent := old.Parent
	for index, child := range parent.Children {
		if child == old {
			next.Parent = parent
			parent.Children[index] = next
			return roots
		}
	}
	return roots
}

// RenderPartial relays out only subtrees under stable layout boundaries that
// contain dirty node ids. It falls back to Render when no safe boundary exists.
func (e *Engine) RenderPartial(roots []*Node, focusedID int, dirty []int) Frame {
	if len(dirty) == 0 || len(e.lastBoxes) == 0 || e.viewport != e.laidOutViewport {
		return e.Render(roots, focusedID)
	}
	previousFocusedID := e.focusedID
	e.syncCaret(roots, focusedID)
	e.roots = roots
	e.focusedID = focusedID
	for _, root := range roots {
		e.syncTransitions(root)
	}
	if e.transitionsInFlight() {
		return e.Render(roots, focusedID)
	}
	index := e.attachNodesToBoxes(roots)
	boundaries := make(map[int]*Box)
	for _, id := range dirty {
		box := index[id]
		if box == nil {
			// A newly inserted node has no retained box. Its parent's children
			// rebind also marks that parent dirty, so the parent's boundary lays
			// out the new subtree. Without another retained dirty box there is
			// no safe partial boundary and the full render below takes over.
			continue
		}
		boundary := findLayoutBoundary(box)
		if boundary == nil || boundary.Node == nil {
			return e.Render(roots, focusedID)
		}
		boundaries[boundary.Node.ID] = boundary
	}
	if len(boundaries) == 0 {
		return e.Render(roots, focusedID)
	}
	boxes := e.lastBoxes
	for _, boundary := range boundaries {
		node := boundary.Node
		// Pin the boundary's outer size. Overflow-scroll pages often get
		// height from a parent flex-grow; measuring them alone expands to
		// content, collapses MaxScrollY, and jumps ScrollTop to 0.
		override := Size{Width: boundary.Width, Height: boundary.Height}
		next := e.layoutElement(e.transitionNode(node), boundary.X, boundary.Y, boundary.AvailW, boundary.AvailH, &override)
		boxes = replaceLaidOutBox(boxes, boundary, next)
	}
	seen := make(map[int]bool)
	for _, root := range roots {
		markSeen(root, seen)
	}
	e.prune(seen)
	e.boxes = boxes
	e.reattach(boxes)
	if previousFocusedID != focusedID && e.revealFocus(boxes, focusedID) {
		return e.Render(roots, focusedID)
	}
	commands := []Command{}
	for _, box := range boxes {
		commands = append(commands, e.commands(box, focusedID, nil, false, "", 1)...)
	}
	var caret *Caret
	if focusedID != 0 {
		if box := findBox(boxes, focusedID); box != nil && isInputNode(box.Node) {
			value := e.inputCaret(box)
			caret = &value
		}
	}
	e.lastBoxes = boxes
	e.lastCommands = commands
	e.lastCaret = caret
	e.laidOutViewport = e.viewport
	for _, st := range e.dragStates {
		st.appliedX, st.appliedY = st.offsetX, st.offsetY
	}
	return Frame{Viewport: e.viewport, Boxes: boxes, Commands: commands, Caret: caret}
}

// paintTopologyMatches refreshes Box.Node pointers and reports whether the
// retained boxes still cover the same node ids and parent/child sets.
func (e *Engine) paintTopologyMatches(roots []*Node) bool {
	if len(e.lastBoxes) == 0 {
		return false
	}
	boxes := make(map[int]*Box)
	var index func(*Box)
	index = func(box *Box) {
		if box == nil || box.Node == nil {
			return
		}
		boxes[box.Node.ID] = box
		for _, child := range box.Children {
			index(child)
		}
	}
	for _, box := range e.lastBoxes {
		index(box)
	}
	var check func(*Node, *Box) bool
	check = func(node *Node, box *Box) bool {
		if node == nil || box == nil || box.Node == nil || box.Node.ID != node.ID {
			return false
		}
		box.Node = node
		if len(box.Children) != len(node.Children) {
			return false
		}
		childBoxes := make(map[int]*Box, len(box.Children))
		for _, child := range box.Children {
			if child.Node == nil {
				return false
			}
			childBoxes[child.Node.ID] = child
		}
		for _, child := range node.Children {
			childBox := childBoxes[child.ID]
			if childBox == nil || !check(child, childBox) {
				return false
			}
			delete(boxes, child.ID)
		}
		delete(boxes, node.ID)
		return true
	}
	if len(e.lastBoxes) != len(roots) {
		return false
	}
	rootBoxes := make(map[int]*Box, len(e.lastBoxes))
	for _, box := range e.lastBoxes {
		if box.Node == nil {
			return false
		}
		rootBoxes[box.Node.ID] = box
	}
	for _, root := range roots {
		box := rootBoxes[root.ID]
		if box == nil || !check(root, box) {
			return false
		}
	}
	return len(boxes) == 0
}

func (e *Engine) reattach(boxes []*Box) {
	var walk func(*Box)
	walk = func(box *Box) {
		if att := box.Node.Attach; att != nil && att.Target != 0 {
			if target := findBox(boxes, att.Target); target != nil {
				pos := attachedPosition(target, Size{Width: box.Width, Height: box.Height}, e.viewport, att)
				translateBox(box, pos.X-box.X, pos.Y-box.Y)
				if box.Height > pos.MaxHeight {
					box.Height = pos.MaxHeight
				}
				if box.Width > pos.MaxWidth {
					box.Width = pos.MaxWidth
				}
			}
		}
		for _, child := range box.Children {
			walk(child)
		}
	}
	for _, box := range boxes {
		walk(box)
	}
}

func translateBox(box *Box, dx, dy float64) {
	if dx == 0 && dy == 0 {
		return
	}
	box.X += dx
	box.Y += dy
	if box.Scrollbar != nil {
		box.Scrollbar.X += dx
		box.Scrollbar.Y += dy
		box.Scrollbar.HitX += dx
		box.Scrollbar.ThumbY += dy
	}
	for _, child := range box.Children {
		translateBox(child, dx, dy)
	}
}

func markSeen(node *Node, seen map[int]bool) {
	seen[node.ID] = true
	for _, child := range node.Children {
		markSeen(child, seen)
	}
}
