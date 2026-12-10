package host

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"strconv"

	"github.com/dop251/goja"
	"github.com/r1cardohj/vuedraw/internal/text"
	"github.com/r1cardohj/vuedraw/internal/ui"
)

type nativeMeasurer struct {
	renderer *renderer
}

func (m nativeMeasurer) Measure(text string, fontSize float64, weight any, lineHeight float64) ui.Size {
	return ui.Size(m.renderer.measureSize(text, fontSize, weight, lineHeight))
}

func (m nativeMeasurer) Layout(content string, width float64, fontSize float64, weight any, spans string, lineHeight float64) *text.Layout {
	return m.renderer.nativeLayout(content, width, fontSize, weight, spans, lineHeight)
}

type nativeLayoutEvent struct {
	ID         int     `json:"id"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Width      float64 `json:"width"`
	Height     float64 `json:"height"`
	ScrollTop  float64 `json:"scrollTop"`
	MaxScrollY float64 `json:"maxScrollY"`
	ClipTop    float64 `json:"clipTop,omitempty"`
	ClipHeight float64 `json:"clipHeight,omitempty"`
}

type nativeLayoutSignature struct {
	event   nativeLayoutEvent
	start   int
	end     int
	virtual bool
}

func nativeBoxEvent(box *ui.Box) nativeLayoutEvent {
	return nativeLayoutEvent{
		X: box.X, Y: box.Y, Width: box.Width, Height: box.Height,
		ScrollTop: box.ScrollTop, MaxScrollY: box.MaxScrollY,
	}
}

func isScrollBox(box *ui.Box) bool {
	if box == nil || box.Node == nil {
		return false
	}
	return box.Node.Type == "scrollview" || box.Node.Style.OverflowY == "scroll"
}

// scrollAncestorClip is the nearest scrolling ancestor's viewport in screen space.
func scrollAncestorClip(box *ui.Box) (top, height float64, ok bool) {
	for parent := box.Parent; parent != nil; parent = parent.Parent {
		if isScrollBox(parent) {
			return parent.Y, parent.Height, true
		}
	}
	return 0, 0, false
}

func nativeLayoutSignatureFor(box *ui.Box) nativeLayoutSignature {
	event := nativeBoxEvent(box)
	clipTop, clipHeight, hasClip := scrollAncestorClip(box)
	if hasClip {
		event.ClipTop = clipTop
		event.ClipHeight = clipHeight
	}
	signature := nativeLayoutSignature{event: event}
	if box.Node.RangeItemHeight > 0 {
		signature.virtual = true
		// Content-tall (mygo MadeWhileShown): coalesce by ~½ screen of ancestor
		// clip. Row estimates are wrong for variable-height markdown blocks and
		// a changing RangeItemHeight was re-dirtying layout every measure.
		if !isScrollBox(box) && hasClip {
			scrollTop := math.Max(0, clipTop-box.Y)
			viewport := math.Max(1, clipHeight)
			step := math.Max(1, viewport/2)
			signature.start = int(math.Floor(scrollTop / step))
			signature.end = int(math.Floor((scrollTop + viewport) / step))
			return signature
		}
		height := math.Max(1, box.Node.RangeItemHeight)
		overscan := max(0, box.Node.RangeOverscan)
		signature.start = max(0, int(math.Floor(event.ScrollTop/height))-overscan)
		signature.end = int(math.Ceil((event.ScrollTop+event.Height)/height)) + overscan
	}
	return signature
}

func sameNativeLayout(previous, next nativeLayoutSignature) bool {
	if next.virtual {
		previous.event.ScrollTop = next.event.ScrollTop
		previous.event.ClipTop = next.event.ClipTop
		previous.event.ClipHeight = next.event.ClipHeight
	}
	previous.event.X = next.event.X
	previous.event.Y = next.event.Y
	return previous == next
}

func (app *application) markDirtyID(id int) {
	if id == 0 {
		return
	}
	for _, existing := range app.dirtyIDs {
		if existing == id {
			return
		}
	}
	app.dirtyIDs = append(app.dirtyIDs, id)
}

func (app *application) renderNativeTree(source string) error {
	var input struct {
		Roots          []*ui.Node `json:"roots"`
		FocusedID      int        `json:"focusedId"`
		FocusVisibleID int        `json:"focusVisibleId"`
	}
	if err := json.Unmarshal([]byte(source), &input); err != nil {
		return fmt.Errorf("parse native UI tree: %w", err)
	}
	app.nativeEnabled = true
	app.nativeRoots = input.Roots
	app.nativeFocusedID = input.FocusedID
	app.nativeFocusVisibleID = input.FocusVisibleID
	app.layoutDirty = true
	app.paintOnly = false
	app.dirtyIDs = nil
	app.rebuildNativeIndex()
	app.pruneCanvasPayloads()
	app.applyCanvasPayloads()
	return app.renderNative()
}

type nativeNodePatch struct {
	ID              int             `json:"id"`
	Type            string          `json:"type"`
	Src             string          `json:"src"`
	Canvas          string          `json:"canvas"`
	Text            string          `json:"text"`
	Value           string          `json:"value"`
	Placeholder     string          `json:"placeholder"`
	Spans           string          `json:"spans"`
	Cursor          int             `json:"cursor"`
	SelectionStart  int             `json:"selectionStart"`
	SelectionEnd    int             `json:"selectionEnd"`
	Selectable      *bool           `json:"selectable"`
	Accessibility   *ui.Accessibility `json:"accessibility"`
	ScrollTop       float64         `json:"scrollTop"`
	Style           ui.Style        `json:"style"`
	Layout          bool            `json:"layout"`
	RangeItemHeight float64         `json:"rangeItemHeight"`
	RangeOverscan   int             `json:"rangeOverscan"`
	Drag            *ui.DragConfig  `json:"drag"`
	Attach          *ui.AttachConfig `json:"attach"`
}

type nativeTreePatch struct {
	FocusedID      int            `json:"focusedId"`
	FocusVisibleID int            `json:"focusVisibleId"`
	Upserts   []nativeNodePatch  `json:"upserts"`
	Children  map[string][]int   `json:"children"`
	Removes   []int              `json:"removes"`
}

func (app *application) rebuildNativeIndex() {
	app.nativeNodes = make(map[int]*ui.Node)
	var walk func(*ui.Node)
	walk = func(node *ui.Node) {
		if node == nil {
			return
		}
		app.nativeNodes[node.ID] = node
		for _, child := range node.Children {
			walk(child)
		}
	}
	for _, root := range app.nativeRoots {
		walk(root)
	}
}

func (app *application) applyNativeUpsert(patch nativeNodePatch) {
	existing := app.nativeNodes[patch.ID]
	layoutDirty, paintDirty := classifyUpsert(existing, patch)
	if layoutDirty {
		app.layoutDirty = true
		app.markDirtyID(patch.ID)
	}
	if paintDirty {
		app.paintOnly = true
	}
	var preservedChildren []*ui.Node
	preservedCanvas := ""
	if existing != nil {
		preservedChildren = existing.Children
		preservedCanvas = existing.Canvas
	}
	node := existing
	if node == nil {
		node = &ui.Node{}
		app.nativeNodes[patch.ID] = node
	}
	node.ID = patch.ID
	node.Type = patch.Type
	node.Src = patch.Src
	node.Canvas = patch.Canvas
	node.Text = patch.Text
	node.Value = patch.Value
	node.Placeholder = patch.Placeholder
	node.Spans = patch.Spans
	node.Cursor = patch.Cursor
	node.SelectionStart = patch.SelectionStart
	node.SelectionEnd = patch.SelectionEnd
	node.Selectable = patch.Selectable
	node.Accessibility = patch.Accessibility
	node.ScrollTop = patch.ScrollTop
	node.Style = patch.Style
	node.Layout = patch.Layout
	node.RangeItemHeight = patch.RangeItemHeight
	node.RangeOverscan = patch.RangeOverscan
	node.Drag = patch.Drag
	node.Attach = patch.Attach
	node.Children = preservedChildren
	if patch.Canvas == "" {
		if payload, ok := app.canvasPayloads[patch.ID]; ok {
			node.Canvas = payload
		} else if preservedCanvas != "" {
			node.Canvas = preservedCanvas
		}
	}
}

func (app *application) rebindNativeChildren(parentID int, childIDs []int) error {
	children := make([]*ui.Node, len(childIDs))
	for index, id := range childIDs {
		child := app.nativeNodes[id]
		if child == nil {
			return fmt.Errorf("unknown child id %d", id)
		}
		children[index] = child
	}
	if parentID == 0 {
		app.nativeRoots = children
		return nil
	}
	parent := app.nativeNodes[parentID]
	if parent == nil {
		return fmt.Errorf("unknown parent id %d", parentID)
	}
	parent.Children = children
	return nil
}

func (app *application) patchNativeTree(source string) error {
	var patch nativeTreePatch
	if err := json.Unmarshal([]byte(source), &patch); err != nil {
		return fmt.Errorf("parse native UI patch: %w", err)
	}
	if !app.nativeEnabled {
		return fmt.Errorf("patchTree called before renderTree")
	}
	if app.nativeNodes == nil {
		app.rebuildNativeIndex()
	}
	app.layoutDirty = false
	app.paintOnly = false
	app.dirtyIDs = app.dirtyIDs[:0]
	rootsRebound := false
	if len(patch.Children) > 0 || len(patch.Removes) > 0 {
		app.layoutDirty = true
	}
	if patch.FocusedID != app.nativeFocusedID || patch.FocusVisibleID != app.nativeFocusVisibleID {
		app.paintOnly = true
	}
	for _, upsert := range patch.Upserts {
		app.applyNativeUpsert(upsert)
	}
	for parentKey, childIDs := range patch.Children {
		parentID, err := strconv.Atoi(parentKey)
		if err != nil {
			return fmt.Errorf("invalid parent id %q: %w", parentKey, err)
		}
		if parentID == 0 {
			rootsRebound = true
			app.layoutDirty = true
		} else {
			app.markDirtyID(parentID)
		}
		if err := app.rebindNativeChildren(parentID, childIDs); err != nil {
			return err
		}
	}
	for _, id := range patch.Removes {
		app.markDirtyID(id)
		delete(app.nativeNodes, id)
	}
	if rootsRebound {
		app.dirtyIDs = nil
	}
	app.nativeFocusedID = patch.FocusedID
	app.nativeFocusVisibleID = patch.FocusVisibleID
	app.pruneCanvasPayloads()
	app.applyCanvasPayloads()
	return app.renderNative()
}

func (app *application) renderNative() error {
	if !app.nativeEnabled {
		return nil
	}
	app.nativeUI.SetViewport(ui.Size(app.renderer.viewport))
	app.nativeUI.SetFocusVisible(app.nativeFocusVisibleID)
	var frame ui.Frame
	dragPaint := app.nativeUI.TakeDragPaint()
	if dragPaint {
		frame = app.nativeUI.ReposeDrag()
	} else if !app.layoutDirty && !app.paintOnly {
		frame = app.nativeUI.RenderScroll()
	} else if app.paintOnly && !app.layoutDirty {
		frame = app.nativeUI.RenderPaint(app.nativeRoots, app.nativeFocusedID)
	} else if app.layoutDirty && len(app.dirtyIDs) > 0 {
		frame = app.nativeUI.RenderPartial(app.nativeRoots, app.nativeFocusedID, app.dirtyIDs)
	} else {
		frame = app.nativeUI.Render(app.nativeRoots, app.nativeFocusedID)
	}
	app.layoutDirty = false
	app.paintOnly = false
	app.dirtyIDs = nil
	commands := make([]renderCommand, len(frame.Commands))
	for index, command := range frame.Commands {
		var clip *clipRect
		if command.Clip != nil {
			value := clipRect(*command.Clip)
			clip = &value
		}
		commands[index] = renderCommand{
			Kind: command.Kind, Owner: command.Owner, Src: command.Src, Canvas: command.Canvas, HoverSpan: command.HoverSpan, X: command.X, Y: command.Y, Width: command.Width, Height: command.Height,
			Color: command.Color, Radius: command.Radius, Radii: command.Radii,
			BorderWidth: command.BorderWidth, BorderColor: command.BorderColor, BorderWidths: command.BorderWidths, Shadow: command.Shadow,
			Text: command.Text, Spans: command.Spans, FontSize: command.FontSize,
			FontWeight: command.FontWeight, LineHeight: command.LineHeight, Opaque: command.Opaque, Background: command.Background,
			SelectionBackground: command.SelectionBackground, SelStart: command.SelStart, SelEnd: command.SelEnd, Clip: clip,
		}
	}
	var caret *caretInfo
	if frame.Caret != nil {
		value := caretInfo(*frame.Caret)
		caret = &value
	}
	// Drag repose only shifts existing commands; skip canvas raster and layout
	// fan-out so spring settle stays on the paint path.
	if !dragPaint {
		app.renderer.prepareCanvases(commands)
	}
	app.renderer.frame = renderFrame{Viewport: size(frame.Viewport), Commands: commands, Caret: caret}
	if !dragPaint {
		if err := app.emitNativeLayout(frame.Boxes); err != nil {
			return err
		}
	}
	ends := app.nativeUI.TakeTransitionEnds()
	if app.transitionEnd != nil {
		for _, id := range ends {
			if _, err := app.transitionEnd(goja.Undefined(), app.js.ToValue(id)); err != nil {
				return err
			}
		}
	}
	if surface, ok := app.nativeSurface.(accessibilitySurface); ok {
		surface.updateAccessibility(app.nativeUI.AccessibilityTree())
	}
	drags := app.nativeUI.TakeDragEvents()
	if app.dragEvent != nil {
		for _, event := range drags {
			payload, _ := json.Marshal(event)
			if _, err := app.dragEvent(goja.Undefined(), app.js.ToValue(event.ID), app.js.ToValue(string(payload))); err != nil {
				return err
			}
		}
	}
	return nil
}

// pruneCanvasPayloads forgets recordings whose node left the tree.
func (app *application) pruneCanvasPayloads() {
	if len(app.canvasPayloads) == 0 {
		return
	}
	for id := range app.canvasPayloads {
		found := false
		for _, root := range app.nativeRoots {
			if findNativeNode(root, id) != nil {
				found = true
				break
			}
		}
		if !found {
			delete(app.canvasPayloads, id)
		}
	}
}

// applyCanvasPayloads restores out-of-band recordings onto the tree the
// view sent again, whose canvas nodes carry no payload of their own.
func (app *application) applyCanvasPayloads() {
	if len(app.canvasPayloads) == 0 {
		return
	}
	for _, root := range app.nativeRoots {
		applyCanvasNode(root, app.canvasPayloads)
	}
}

func applyCanvasNode(node *ui.Node, payloads map[int]string) {
	if node.Type == "canvas" {
		if payload, ok := payloads[node.ID]; ok {
			node.Canvas = payload
		}
	}
	for _, child := range node.Children {
		applyCanvasNode(child, payloads)
	}
}

// setCanvas records a canvas recording published out of band, by owner
// node id. Canvas payloads change every animation frame while the rest of
// the tree does not, so they bypass the tree: the host rebuilds its
// commands from the tree it already holds instead of asking Vue to
// re-render, which keeps a per-frame canvas update from paying the
// whole-tree JSON round trip.
func (app *application) setCanvas(id int, payload string) {
	if id == 0 || app.canvasPayloads[id] == payload {
		return
	}
	if payload == "" {
		delete(app.canvasPayloads, id)
	} else {
		app.canvasPayloads[id] = payload
	}
	for _, root := range app.nativeRoots {
		if node := findNativeNode(root, id); node != nil {
			node.Canvas = payload
			if err := app.renderNative(); err != nil {
				log.Printf("render native UI: %v", err)
			}
			app.invalidate()
			return
		}
	}
}

func findNativeNode(node *ui.Node, id int) *ui.Node {
	if node.ID == id {
		return node
	}
	for _, child := range node.Children {
		if found := findNativeNode(child, id); found != nil {
			return found
		}
	}
	return nil
}

func (app *application) emitNativeLayout(boxes []*ui.Box) error {
	if app.layout == nil {
		return nil
	}
	seen := make(map[int]bool)
	var emit func(*ui.Box) error
	emit = func(box *ui.Box) error {
		seen[box.Node.ID] = true
		if box.Node.Layout {
			signature := nativeLayoutSignatureFor(box)
			signature.event.ID = box.Node.ID
			if previous, ok := app.nativeLayouts[box.Node.ID]; !ok || !sameNativeLayout(previous, signature) {
				encoded, _ := json.Marshal(signature.event)
				if _, err := app.layout(goja.Undefined(), app.js.ToValue(box.Node.ID), app.js.ToValue(string(encoded))); err != nil {
					return err
				}
				app.nativeLayouts[box.Node.ID] = signature
			}
		}
		for _, child := range box.Children {
			if err := emit(child); err != nil {
				return err
			}
		}
		return nil
	}
	for _, box := range boxes {
		if err := emit(box); err != nil {
			return err
		}
	}
	for id := range app.nativeLayouts {
		if !seen[id] {
			delete(app.nativeLayouts, id)
		}
	}
	return nil
}

func (app *application) requestNativeAnimationFrame(callback func(float64)) (int, error) {
	id := app.animationNextID
	app.animationNextID++
	app.nativeAnimationFrames[id] = callback
	if app.scheduleFrame != nil {
		app.scheduleFrame(id)
	} else {
		app.pendingFrames[id] = struct{}{}
	}
	return id, nil
}
