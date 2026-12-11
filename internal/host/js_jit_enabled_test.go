//go:build moejs_jit

package host

import (
	"testing"

	"github.com/MoeForge/moejs"
)

func TestMoejsJITOnWhenTagged(t *testing.T) {
	_ = newJSRuntime()
	if !moejs.JITEnabled() {
		t.Fatal("expected JIT on in a moejs_jit build (build/release tag only; no runtime toggle)")
	}
}
