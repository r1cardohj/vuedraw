package ui

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type transform struct {
	tx, ty float64
	sx, sy float64
}

var transformFunc = regexp.MustCompile(`([a-zA-Z]+)\s*\(([^)]*)\)`)

func transformArgs(raw string) []float64 {
	var args []float64
	for _, field := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
		value, err := strconv.ParseFloat(strings.TrimSuffix(field, "px"), 64)
		if err != nil {
			return nil
		}
		args = append(args, value)
	}
	return args
}

func parseTransform(value string) transform {
	t := transform{sx: 1, sy: 1}
	for _, match := range transformFunc.FindAllStringSubmatch(value, -1) {
		args := transformArgs(match[2])
		if len(args) == 0 {
			continue
		}
		switch match[1] {
		case "translate":
			t.tx = args[0]
			if len(args) > 1 {
				t.ty = args[1]
			}
		case "translateX":
			t.tx = args[0]
		case "translateY":
			t.ty = args[0]
		case "scale":
			t.sx = args[0]
			t.sy = args[0]
			if len(args) > 1 {
				t.sy = args[1]
			}
		}
	}
	// Font sizes must stay positive: fontSize() falls back to 16 at <= 0.
	t.sx = math.Max(t.sx, 0.001)
	t.sy = math.Max(t.sy, 0.001)
	return t
}

func shiftBox(box *Box, dx, dy float64) {
	box.X += dx
	box.Y += dy
	if bar := box.Scrollbar; bar != nil {
		bar.X += dx
		bar.HitX += dx
		bar.Y += dy
		bar.ThumbY += dy
	}
	for _, child := range box.Children {
		shiftBox(child, dx, dy)
	}
}

func scaleLength(value any, scale float64) any {
	switch value := value.(type) {
	case float64:
		return value * scale
	case int:
		return float64(value) * scale
	case string:
		if strings.HasSuffix(value, "px") {
			if parsed, err := strconv.ParseFloat(strings.TrimSuffix(value, "px"), 64); err == nil {
				return strconv.FormatFloat(parsed*scale, 'f', -1, 64) + "px"
			}
		}
	}
	return value
}

func scalePtr(value *float64, scale float64) *float64 {
	if value == nil {
		return nil
	}
	scaled := *value * scale
	return &scaled
}

// fixedLength resolves a length that is not a percentage.
func fixedLength(value any) (float64, bool) {
	switch value := value.(type) {
	case float64:
		return value, true
	case int:
		return float64(value), true
	case string:
		if !strings.HasSuffix(value, "%") {
			parsed, err := strconv.ParseFloat(strings.TrimSuffix(value, "px"), 64)
			return parsed, err == nil
		}
	}
	return 0, false
}

func scaleStyle(style Style, sx, sy float64) Style {
	scaled := style
	scaled.Width = scaleLength(style.Width, sx)
	scaled.Height = scaleLength(style.Height, sy)
	scaled.MinWidth = scaleLength(style.MinWidth, sx)
	scaled.MaxWidth = scaleLength(style.MaxWidth, sx)
	scaled.MinHeight = scaleLength(style.MinHeight, sy)
	scaled.MaxHeight = scaleLength(style.MaxHeight, sy)
	scaled.Left = scaleLength(style.Left, sx)
	scaled.Right = scaleLength(style.Right, sx)
	scaled.Top = scaleLength(style.Top, sy)
	scaled.Bottom = scaleLength(style.Bottom, sy)
	if sx == sy {
		scaled.Inset = scaleLength(style.Inset, sx)
	} else if value, ok := fixedLength(style.Inset); ok {
		scaled.Inset = nil
		if style.Left == nil {
			scaled.Left = value * sx
		}
		if style.Right == nil {
			scaled.Right = value * sx
		}
		if style.Top == nil {
			scaled.Top = value * sy
		}
		if style.Bottom == nil {
			scaled.Bottom = value * sy
		}
	}
	if sx == sy {
		scaled.Padding = scalePtr(style.Padding, sx)
		scaled.PaddingTop = scalePtr(style.PaddingTop, sy)
		scaled.PaddingRight = scalePtr(style.PaddingRight, sx)
		scaled.PaddingBottom = scalePtr(style.PaddingBottom, sy)
		scaled.PaddingLeft = scalePtr(style.PaddingLeft, sx)
		scaled.Margin = scalePtr(style.Margin, sx)
		scaled.MarginTop = scalePtr(style.MarginTop, sy)
		scaled.MarginRight = scalePtr(style.MarginRight, sx)
		scaled.MarginBottom = scalePtr(style.MarginBottom, sy)
		scaled.MarginLeft = scalePtr(style.MarginLeft, sx)
		scaled.BorderWidth = style.BorderWidth * sx
		scaled.BorderTopWidth = scalePtr(style.BorderTopWidth, sy)
		scaled.BorderRightWidth = scalePtr(style.BorderRightWidth, sx)
		scaled.BorderBottomWidth = scalePtr(style.BorderBottomWidth, sy)
		scaled.BorderLeftWidth = scalePtr(style.BorderLeftWidth, sx)
	} else {
		padding := edgesOf(style)
		scaled.Padding = nil
		scaled.PaddingTop = scalePtr(&padding.top, sy)
		scaled.PaddingRight = scalePtr(&padding.right, sx)
		scaled.PaddingBottom = scalePtr(&padding.bottom, sy)
		scaled.PaddingLeft = scalePtr(&padding.left, sx)
		margin := marginsOf(style)
		scaled.Margin = nil
		scaled.MarginTop = scalePtr(&margin.top, sy)
		scaled.MarginRight = scalePtr(&margin.right, sx)
		scaled.MarginBottom = scalePtr(&margin.bottom, sy)
		scaled.MarginLeft = scalePtr(&margin.left, sx)
		widths := borderWidths(style)
		scaled.BorderWidth = 0
		scaled.BorderTopWidth = scalePtr(&widths[0], sy)
		scaled.BorderRightWidth = scalePtr(&widths[1], sx)
		scaled.BorderBottomWidth = scalePtr(&widths[2], sy)
		scaled.BorderLeftWidth = scalePtr(&widths[3], sx)
	}
	if style.FlexDirection == "row" {
		scaled.Gap = style.Gap * sx
	} else {
		scaled.Gap = style.Gap * sy
	}
	scaled.FontSize = style.FontSize * sy
	scaled.BorderRadius = style.BorderRadius * sx
	scaled.BorderTopLeftRadius = scalePtr(style.BorderTopLeftRadius, sx)
	scaled.BorderTopRightRadius = scalePtr(style.BorderTopRightRadius, sx)
	scaled.BorderBottomLeftRadius = scalePtr(style.BorderBottomLeftRadius, sx)
	scaled.BorderBottomRightRadius = scalePtr(style.BorderBottomRightRadius, sx)
	if style.Transform != "" {
		t := parseTransform(style.Transform)
		scaled.Transform = fmt.Sprintf("translate(%gpx, %gpx) scale(%g, %g)", t.tx*sx, t.ty*sy, t.sx, t.sy)
	}
	return scaled
}

func scaleNode(node *Node, sx, sy float64) *Node {
	copied := *node
	copied.Style = scaleStyle(node.Style, sx, sy)
	copied.ScrollTop = node.ScrollTop * sy
	copied.RangeItemHeight = node.RangeItemHeight * sy
	if len(node.Children) > 0 {
		copied.Children = make([]*Node, len(node.Children))
		for index, child := range node.Children {
			copied.Children[index] = scaleNode(child, sx, sy)
		}
	}
	return &copied
}