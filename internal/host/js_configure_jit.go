//go:build moejs_jit

package host

import (
	"log"

	"github.com/MoeForge/moejs"
)

// enableCompiledMoejsJIT turns JIT on for binaries built with -tags moejs_jit.
// VueDraw does not expose a runtime MOEJS_JIT toggle; ship interpreter-only
// or JIT by choosing the build tag at build/release time
// (vuedraw.config.json `moejs.jit`, overridden by --jit / --no-jit).
func enableCompiledMoejsJIT() {
	if moejs.SetJIT(true) {
		log.Printf("[moejs] JIT enabled")
		return
	}
	log.Printf("[moejs] JIT requested by the moejs_jit build tag but unavailable on this host; running the interpreter")
}
