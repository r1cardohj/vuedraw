package host

import (
	"encoding/json"
	"fmt"
	"log"
	"math"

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

func nativeLayoutSignatureFor(box *ui.Box) nativeLayoutSignature {
	event := nativeBoxEvent(box)
	signature := nativeLayoutSignature{event: event}
	if box.Node.RangeItemHeight > 0 {
		height := math.Max(1, box.Node.RangeItemHeight)
		overscan := max(0, box.Node.RangeOverscan)
		signature.virtual = true
		signature.start = max(0, int(math.Floor(event.ScrollTop/height))-overscan)
		signature.end = int(math.Ceil((event.ScrollTop+event.Height)/height)) + overscan
	}
	return signature
}

func sameNativeLayout(previous, next nativeLayoutSignature) bool {
	if next.virtual {
		previous.event.ScrollTop = next.event.ScrollTop
	}
	previous.event.X = next.event.X
	previous.event.Y = next.event.Y
	return previous == next
}

func (app *application) renderNativeTree(source string) error {
	var input struct {
		Roots     []*ui.Node `json:"roots"`
		FocusedID int        `json:"focusedId"`
	}
	if err := json.Unmarshal([]byte(source), &input); err != nil {
		return fmt.Errorf("parse native UI tree: %w", err)
	}
	app.nativeEnabled = true
	app.nativeRoots = input.Roots
	app.nativeFocusedID = input.FocusedID
	app.pruneCanvasPayloads()
	app.applyCanvasPayloads()
	return app.renderNative()
}

func (app *application) renderNative() error {
	if !app.nativeEnabled {
		return nil
	}
	app.nativeUI.SetViewport(ui.Size(app.renderer.viewport))
	var frame ui.Frame
	if app.nativeUI.TakeDragPaint() {
		frame = app.nativeUI.ReposeDrag()
	} else {
		frame = app.nativeUI.Render(app.nativeRoots, app.nativeFocusedID)
	}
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
	app.renderer.prepareCanvases(commands)
	app.renderer.frame = renderFrame{Viewport: size(frame.Viewport), Commands: commands, Caret: caret}
	if err := app.emitNativeLayout(frame.Boxes); err != nil {
		return err
	}
	ends := app.nativeUI.TakeTransitionEnds()
	if app.transitionEnd != nil {
		for _, id := range ends {
			if _, err := app.transitionEnd(goja.Undefined(), app.js.ToValue(id)); err != nil {
				return err
			}
		}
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
	if app.scheduleFrame == nil {
		return 0, fmt.Errorf("animation frames require a running window")
	}
	id := app.animationNextID
	app.animationNextID++
	app.nativeAnimationFrames[id] = callback
	app.scheduleFrame(id)
	return id, nil
}
