//go:build vuedraw_fontfallback || !((windows && (amd64 || arm64)) || darwin || (linux && !android && (amd64 || arm64)) || js)

package host

import _ "embed"

// The software text fallback is embedded only where the platform has no
// text engine (see internal/text), or when built with
// -tags vuedraw_fontfallback. Desktop builds use the platform engine and
// leave these bytes out of the binary.

//go:embed assets/Inter_400Regular.ttf
var regularFont []byte

//go:embed assets/Inter_600SemiBold.ttf
var semiBoldFont []byte
