package host

import (
	"reflect"

	"github.com/r1cardohj/vuedraw/internal/ui"
)

func sameFloatPtr(a, b *float64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func sameAny(a, b any) bool {
	return reflect.DeepEqual(a, b)
}

// layoutStyleEqual reports whether style fields that affect geometry match.
func layoutStyleEqual(a, b ui.Style) bool {
	return sameAny(a.Width, b.Width) &&
		sameAny(a.Height, b.Height) &&
		sameAny(a.MinWidth, b.MinWidth) &&
		sameAny(a.MaxWidth, b.MaxWidth) &&
		sameAny(a.MinHeight, b.MinHeight) &&
		sameAny(a.MaxHeight, b.MaxHeight) &&
		sameFloatPtr(a.Padding, b.Padding) &&
		sameFloatPtr(a.PaddingTop, b.PaddingTop) &&
		sameFloatPtr(a.PaddingRight, b.PaddingRight) &&
		sameFloatPtr(a.PaddingBottom, b.PaddingBottom) &&
		sameFloatPtr(a.PaddingLeft, b.PaddingLeft) &&
		sameFloatPtr(a.Margin, b.Margin) &&
		sameFloatPtr(a.MarginTop, b.MarginTop) &&
		sameFloatPtr(a.MarginRight, b.MarginRight) &&
		sameFloatPtr(a.MarginBottom, b.MarginBottom) &&
		sameFloatPtr(a.MarginLeft, b.MarginLeft) &&
		a.Gap == b.Gap &&
		sameFloatPtr(a.FlexGrow, b.FlexGrow) &&
		sameFloatPtr(a.FlexShrink, b.FlexShrink) &&
		a.FlexDirection == b.FlexDirection &&
		a.AlignItems == b.AlignItems &&
		a.JustifyContent == b.JustifyContent &&
		a.Position == b.Position &&
		sameAny(a.Inset, b.Inset) &&
		sameAny(a.Top, b.Top) &&
		sameAny(a.Right, b.Right) &&
		sameAny(a.Bottom, b.Bottom) &&
		sameAny(a.Left, b.Left) &&
		a.ZIndex == b.ZIndex &&
		a.ScrollBehavior == b.ScrollBehavior &&
		a.OverflowY == b.OverflowY &&
		a.FontSize == b.FontSize &&
		sameAny(a.FontWeight, b.FontWeight) &&
		a.LineHeight == b.LineHeight &&
		a.Wrap == b.Wrap
}

// paintStyleEqual reports whether paint-only style fields match.
func paintStyleEqual(a, b ui.Style) bool {
	return sameFloatPtr(a.Opacity, b.Opacity) &&
		a.Transform == b.Transform &&
		a.Transition == b.Transition &&
		a.Indeterminate == b.Indeterminate &&
		a.BackgroundColor == b.BackgroundColor &&
		a.BorderRadius == b.BorderRadius &&
		sameFloatPtr(a.BorderTopLeftRadius, b.BorderTopLeftRadius) &&
		sameFloatPtr(a.BorderTopRightRadius, b.BorderTopRightRadius) &&
		sameFloatPtr(a.BorderBottomLeftRadius, b.BorderBottomLeftRadius) &&
		sameFloatPtr(a.BorderBottomRightRadius, b.BorderBottomRightRadius) &&
		a.BorderWidth == b.BorderWidth &&
		a.BorderColor == b.BorderColor &&
		sameFloatPtr(a.BorderTopWidth, b.BorderTopWidth) &&
		sameFloatPtr(a.BorderRightWidth, b.BorderRightWidth) &&
		sameFloatPtr(a.BorderBottomWidth, b.BorderBottomWidth) &&
		sameFloatPtr(a.BorderLeftWidth, b.BorderLeftWidth) &&
		a.PointerEvents == b.PointerEvents &&
		a.BoxShadow == b.BoxShadow &&
		a.Color == b.Color
}

// classifyUpsert returns whether applying patch to existing requires layout
// and/or paint. A new node is always layout dirty.
func classifyUpsert(existing *ui.Node, patch nativeNodePatch) (layoutDirty, paintDirty bool) {
	if existing == nil {
		return true, true
	}
	if existing.Type != patch.Type ||
		existing.Src != patch.Src ||
		(patch.Type == "text" || patch.Type == "button") && existing.Text != patch.Text ||
		existing.Value != patch.Value ||
		existing.Placeholder != patch.Placeholder ||
		existing.Spans != patch.Spans ||
		existing.ScrollTop != patch.ScrollTop ||
		existing.Layout != patch.Layout ||
		existing.RangeItemHeight != patch.RangeItemHeight ||
		existing.RangeOverscan != patch.RangeOverscan ||
		!sameAny(existing.Drag, patch.Drag) ||
		!sameAny(existing.Attach, patch.Attach) ||
		!layoutStyleEqual(existing.Style, patch.Style) {
		layoutDirty = true
	}
	canvasChanged := patch.Canvas != "" && patch.Canvas != existing.Canvas
	if canvasChanged ||
		existing.Cursor != patch.Cursor ||
		existing.SelectionStart != patch.SelectionStart ||
		existing.SelectionEnd != patch.SelectionEnd ||
		!sameAny(existing.Selectable, patch.Selectable) ||
		!paintStyleEqual(existing.Style, patch.Style) {
		paintDirty = true
	}
	return layoutDirty, paintDirty
}
