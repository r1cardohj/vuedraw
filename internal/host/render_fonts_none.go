//go:build !vuedraw_fontfallback && ((windows && (amd64 || arm64)) || darwin || (linux && !android && (amd64 || arm64)) || js)

package host

// Desktop builds use the platform text engine (DirectWrite, Core Text or
// Pango), so the software fallback fonts are not embedded. Build with
// -tags vuedraw_fontfallback to include them anyway.
var (
	regularFont  []byte
	semiBoldFont []byte
)
