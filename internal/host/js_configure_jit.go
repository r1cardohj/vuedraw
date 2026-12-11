//go:build moejs_jit

package host

import "github.com/MoeForge/moejs"

// enableCompiledMoejsJIT turns JIT on for binaries built with -tags moejs_jit.
// VueDraw does not expose a runtime MOEJS_JIT toggle; ship interpreter-only
// or JIT by choosing the build tag at build/release time.
func enableCompiledMoejsJIT() {
	moejs.SetJIT(true)
}
