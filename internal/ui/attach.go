package ui

import (
	"math"
	"strings"
)

// AttachConfig pins a box to another node's live layout box. The placement
// is resolved against the target's current box each frame (flip, shift and
// edge margins), so an overlay follows its anchor through scroll without the
// view re-rendering or holding a stale rect.
type AttachConfig struct {
	Target        int     `json:"target"`
	Placement     string  `json:"placement"`
	Offset        float64 `json:"offset"`
	EdgeMargin    float64 `json:"edgeMargin"`
	OverlayOffset float64 `json:"overlayOffset"`
	Flip          bool    `json:"flip"`
	Shift         bool    `json:"shift"`
}

type attachPosition struct {
	X         float64
	Y         float64
	MaxHeight float64
	MaxWidth  float64
}

func attachClamp(value, low, high float64) float64 {
	return math.Min(math.Max(value, low), high)
}

func attachAlignCoord(anchorStart, anchorSize, panelSize float64, align string) float64 {
	switch align {
	case "start":
		return anchorStart
	case "end":
		return anchorStart + anchorSize - panelSize
	default:
		return anchorStart + (anchorSize-panelSize)/2
	}
}

var attachOpposite = map[string]string{"top": "bottom", "bottom": "top", "left": "right", "right": "left"}

// attachedPosition places a panel of the given size beside the target box in
// window coordinates, flipping to the opposite side when the requested one
// lacks room and shifting inside the viewport keeping edgeMargin. It mirrors
// the JS computePosition so attached overlays resolve against the live box.
func attachedPosition(t *Box, panel Size, viewport Size, cfg *AttachConfig) attachPosition {
	offset := cfg.Offset
	edge := cfg.EdgeMargin
	placement := cfg.Placement
	if placement == "" {
		placement = "bottom-start"
	}
	fullHeight := math.Max(0, viewport.Height-edge*2)
	fullWidth := math.Max(0, viewport.Width-edge*2)

	if placement == "overlay" {
		x := t.X
		y := t.Y - cfg.OverlayOffset
		if cfg.Shift {
			x = attachClamp(x, edge, math.Max(edge, viewport.Width-edge-panel.Width))
			y = attachClamp(y, edge, math.Max(edge, viewport.Height-edge-panel.Height))
		}
		return attachPosition{X: x, Y: y, MaxHeight: fullHeight, MaxWidth: fullWidth}
	}

	side := placement
	align := "center"
	if dash := strings.IndexByte(placement, '-'); dash >= 0 {
		side = placement[:dash]
		align = placement[dash+1:]
	}
	space := map[string]float64{
		"top":    t.Y - offset - edge,
		"bottom": viewport.Height - edge - (t.Y + t.Height + offset),
		"left":   t.X - offset - edge,
		"right":  viewport.Width - edge - (t.X + t.Width + offset),
	}
	chosen := side
	needed := panel.Height
	if side == "left" || side == "right" {
		needed = panel.Width
	}
	if cfg.Flip && space[side] < needed && space[attachOpposite[side]] > space[side] {
		chosen = attachOpposite[side]
	}

	var x, y float64
	switch chosen {
	case "top":
		x = attachAlignCoord(t.X, t.Width, panel.Width, align)
		y = t.Y - offset - panel.Height
	case "bottom":
		x = attachAlignCoord(t.X, t.Width, panel.Width, align)
		y = t.Y + t.Height + offset
	case "left":
		x = t.X - offset - panel.Width
		y = attachAlignCoord(t.Y, t.Height, panel.Height, align)
	case "right":
		x = t.X + t.Width + offset
		y = attachAlignCoord(t.Y, t.Height, panel.Height, align)
	}
	if cfg.Shift {
		x = attachClamp(x, edge, math.Max(edge, viewport.Width-edge-panel.Width))
		y = attachClamp(y, edge, math.Max(edge, viewport.Height-edge-panel.Height))
	}
	vertical := chosen == "top" || chosen == "bottom"
	maxHeight, maxWidth := fullHeight, fullWidth
	if vertical {
		maxHeight = math.Max(0, space[chosen])
	} else {
		maxWidth = math.Max(0, space[chosen])
	}
	return attachPosition{X: x, Y: y, MaxHeight: maxHeight, MaxWidth: maxWidth}
}