//go:build !moejs

package host

import "testing"

func TestHotReloadRequested(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   bool
	}{
		{name: "component update", source: "//# vuedraw-hmr {\"fullReload\":false}\napp()", want: true},
		{name: "full update", source: "//# vuedraw-hmr {\"fullReload\":true}\napp()"},
		{name: "production bundle", source: "app()"},
		{name: "invalid manifest", source: "//# vuedraw-hmr nope\napp()"},
		{name: "manifest must be first", source: "\n//# vuedraw-hmr {\"fullReload\":false}\napp()"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := hotReloadRequested(test.source); got != test.want {
				t.Fatalf("hotReloadRequested() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestFullReloadUpdatesNativeFeatures(t *testing.T) {
	app, err := newApplicationFromSource("app.js", `
globalThis.__vuedrawNative.configureWindow("{\"native\":{\"features\":[\"fs\"]}}");
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
`)
	if err != nil {
		t.Fatal(err)
	}
	if !app.nativeFeatures["fs"] {
		t.Fatal("initial native feature was not enabled")
	}
	err = app.reloadFromSource(`
globalThis.__vuedrawNative.configureWindow("{\"native\":{\"features\":[\"http\"]}}");
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
`)
	if err != nil {
		t.Fatal(err)
	}
	if app.nativeFeatures["fs"] || !app.nativeFeatures["http"] {
		t.Fatalf("reloaded native features = %+v", app.nativeFeatures)
	}
}

func TestHotReloadPreservesJavaScriptRuntime(t *testing.T) {
	app, err := newApplicationFromSource("app.js", `
globalThis.evaluations = 1;
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
`)
	if err != nil {
		t.Fatalf("newApplicationFromSource: %v", err)
	}
	initialRuntime := app.js
	initialNative := app.native

	err = app.reloadFromSource("//# vuedraw-hmr {\"fullReload\":false}\nglobalThis.evaluations += 1;")
	if err != nil {
		t.Fatalf("hot reload: %v", err)
	}
	if app.js != initialRuntime {
		t.Fatal("hot reload replaced the JavaScript runtime")
	}
	if got := app.js.Get("evaluations").ToInteger(); got != 2 {
		t.Fatalf("evaluations = %d, want 2", got)
	}

	err = app.reloadFromSource(`//# vuedraw-hmr {"fullReload":true}
globalThis.evaluations = 10;
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
`)
	if err != nil {
		t.Fatalf("full reload: %v", err)
	}
	if app.js == initialRuntime {
		t.Fatal("full reload retained the JavaScript runtime")
	}
	if app.native != initialNative {
		t.Fatal("full reload replaced the native bridge state")
	}
	if got := app.js.Get("evaluations").ToInteger(); got != 10 {
		t.Fatalf("evaluations = %d, want 10", got)
	}
}
