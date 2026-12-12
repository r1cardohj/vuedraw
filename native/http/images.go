package http

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/r1cardohj/vuedraw/internal/imagefetch"
)

// init installs the remote-image loader for the host renderer. Importing
// this package (native.features "http" in vuedraw.config.json) is what puts
// net/http and the TLS stack in the application binary.
func init() {
	imagefetch.Set(fetchImage)
}

// fetchImage downloads a remote image source for the host renderer.
func fetchImage(src string) ([]byte, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(src)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("image fetch: %s", resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 32<<20))
}
