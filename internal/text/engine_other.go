//go:build !(windows && (amd64 || arm64)) && !darwin && !(linux && !android && (amd64 || arm64)) && !android

package text

func newEngine() engine { return &stubEngine{} }
