// Package imagefetch holds the host's optional remote-image loader.
//
// The host calls Load for http(s) image sources. The loader is installed by
// the optional native/http package, so applications that do not enable the
// http feature never link net/http or its TLS stack.
package imagefetch

import "errors"

// ErrUnavailable is returned by Load when no loader is installed, which
// means the build does not include the http native feature.
var ErrUnavailable = errors.New("imagefetch: remote image loading is not linked into this build")

var loader func(src string) ([]byte, error)

// Set installs the loader; nil removes it. Install it during package init,
// before images load.
func Set(fn func(src string) ([]byte, error)) {
	loader = fn
}

// Available reports whether a loader is installed.
func Available() bool {
	return loader != nil
}

// Load fetches src with the installed loader.
func Load(src string) ([]byte, error) {
	if loader == nil {
		return nil, ErrUnavailable
	}
	return loader(src)
}
