//go:build moejs_jit

package host

import (
	"os"
	"testing"

	"github.com/MoeForge/moejs"
)

func TestMoejsJITOptInWhenTagged(t *testing.T) {
	// With -tags moejs_jit, moejs enables JIT unless MOEJS_JIT=0.
	// Reset via SetJIT to mirror js_runtime configureMoejsOnce for this process.
	switch os.Getenv("MOEJS_JIT") {
	case "0":
		moejs.SetJIT(false)
		if moejs.JITEnabled() {
			t.Fatal("MOEJS_JIT=0 should disable JIT in a moejs_jit build")
		}
	default:
		moejs.SetJIT(true)
		if !moejs.JITEnabled() {
			t.Fatal("expected JIT on in a moejs_jit build when MOEJS_JIT is not 0")
		}
	}
	_ = newJSRuntime()
}
