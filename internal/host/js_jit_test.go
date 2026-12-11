//go:build !moejs_jit

package host

import (
	"testing"

	"github.com/MoeForge/moejs"
)

func TestMoejsJITDefaultOffInUntaggedBuilds(t *testing.T) {
	// CI and default `go test ./...` must not pass -tags moejs_jit.
	if moejs.JITEnabled() {
		t.Fatal("moejs JIT is on; default builds must use the interpreter (omit -tags moejs_jit)")
	}
	_ = newJSRuntime()
	if moejs.JITEnabled() {
		t.Fatal("creating a runtime must not enable JIT without -tags moejs_jit")
	}
}
