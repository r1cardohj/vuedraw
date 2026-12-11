//go:build !moejs

package host

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strconv"
	"strings"
	"testing"

	"github.com/r1cardohj/vuedraw/internal/ui"
)

func TestImageAndLinkThroughBridge(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	draw.Draw(src, src.Bounds(), image.NewUniform(color.NRGBA{R: 200, G: 30, B: 30, A: 255}), image.Point{}, draw.Src)
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		t.Fatal(err)
	}
	url := "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	payload, _ := json.Marshal(map[string]string{"src": url})
	app, err := newApplicationFromSource("app.js", `
globalThis.__vuedrawDesktop = { dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}, layout() {} };
globalThis.loadResult = "";
globalThis.__vuedrawNative.invoke("image.load", `+strconv.Quote(string(payload))+`).then(
  v => { globalThis.loadResult = v; },
  e => { globalThis.loadResult = "err:" + String(e); }
);
`)
	if err != nil {
		t.Fatal(err)
	}
	result := waitNativeResult(t, app)
	if result.err != nil {
		t.Fatal(result.err)
	}
	app.completeNativeResult(result)
	if err := app.processNativeResults(); err != nil {
		t.Fatal(err)
	}
	if got := app.js.Get("loadResult").String(); !strings.Contains(got, `"width":2`) {
		t.Fatalf("image.load result = %q", got)
	}

	renderNativeFixture(t, app, []*ui.Node{{ID: 1, Type: "image", Src: url, Style: ui.Style{Width: 20.0, Height: 20.0}}})
	frame := app.renderer.rasterize()
	i := (10*frame.Width + 10) * 4
	if frame.Pixels[i+2] < 150 || frame.Pixels[i] > 100 {
		t.Fatalf("image pixel = %v, want red", frame.Pixels[i:i+4])
	}

	renderNativeFixture(t, app, []*ui.Node{{
		ID: 2, Type: "text", Text: "see docs now",
		Spans: `[{"end":4},{"end":8,"color":"#0969da","url":"https://example.com"},{"end":12}]`,
		Style: ui.Style{Wrap: true, Width: 300.0},
	}})
	box := app.nativeUI.HitTest(60, 8)
	app.nativeUI.Pointer(box, "pointermove", 60, 8)
	hover := -2
	for _, c := range app.renderer.frame.Commands {
		if c.Kind == "text" {
			hover = c.HoverSpan
		}
	}
	if hover != 1 {
		t.Fatalf("hover span = %d, want 1", hover)
	}
}

func TestOpenURLRejectsUnsafeScheme(t *testing.T) {
	app, err := newApplicationFromSource("app.js", `
globalThis.__vuedrawDesktop = { dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}, layout() {} };
globalThis.__vuedrawNative.invoke("os.openURL", "{\"url\":\"javascript:alert(1)\"}");
`)
	if err != nil {
		t.Fatal(err)
	}
	result := waitNativeResult(t, app)
	if result.err == nil {
		t.Fatal("javascript: scheme accepted")
	}
}
