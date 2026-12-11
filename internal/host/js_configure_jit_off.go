//go:build !moejs_jit

package host

// enableCompiledMoejsJIT is a no-op in interpreter-only builds.
func enableCompiledMoejsJIT() {}
