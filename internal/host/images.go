package host

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"strings"
	"sync"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"github.com/r1cardohj/vuedraw/internal/imagefetch"
)

// errRemoteImageFeature tells the app how to enable http(s) image sources.
var errRemoteImageFeature = errors.New(`remote image sources require the "http" native feature`)

func isRemoteImageSource(src string) bool {
	return strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://")
}

var images = struct {
	sync.Mutex
	m map[string]image.Image
}{m: map[string]image.Image{}}

func cachedImage(src string) (image.Image, bool) {
	images.Lock()
	defer images.Unlock()
	img, ok := images.m[src]
	return img, ok
}

func loadImage(src string) (image.Image, error) {
	if img, ok := cachedImage(src); ok {
		return img, nil
	}
	var raw []byte
	switch {
	case strings.HasPrefix(src, "data:"):
		comma := strings.Index(src, ",")
		if comma < 0 {
			return nil, fmt.Errorf("invalid data URL")
		}
		decoded, err := base64.StdEncoding.DecodeString(src[comma+1:])
		if err != nil {
			return nil, err
		}
		raw = decoded
	case isRemoteImageSource(src):
		var err error
		raw, err = imagefetch.Load(src)
		if errors.Is(err, imagefetch.ErrUnavailable) {
			return nil, errRemoteImageFeature
		}
		if err != nil {
			return nil, err
		}
	default:
		var err error
		raw, err = os.ReadFile(src)
		if err != nil {
			return nil, err
		}
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	images.Lock()
	images.m[src] = img
	images.Unlock()
	return img, nil
}

// imagePixels extracts a rectangle as tightly packed RGBA or BGRA bytes,
// copying rows directly when the image is an RGBA bitmap.
func imagePixels(img image.Image, rect image.Rectangle, bgra bool) []byte {
	w, h := rect.Dx(), rect.Dy()
	pix := make([]byte, w*h*4)
	if rgba, ok := img.(*image.RGBA); ok {
		for y := 0; y < h; y++ {
			src := rgba.Pix[(rect.Min.Y+y)*rgba.Stride+rect.Min.X*4:][:w*4]
			dst := pix[y*w*4:][:w*4]
			if bgra {
				for i := 0; i < len(src); i += 4 {
					dst[i], dst[i+1], dst[i+2], dst[i+3] = src[i+2], src[i+1], src[i], src[i+3]
				}
			} else {
				copy(dst, src)
			}
		}
		return pix
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b, a := img.At(rect.Min.X+x, rect.Min.Y+y).RGBA()
			i := (y*w + x) * 4
			if bgra {
				pix[i], pix[i+1], pix[i+2], pix[i+3] = byte(b>>8), byte(g>>8), byte(r>>8), byte(a>>8)
			} else {
				pix[i], pix[i+1], pix[i+2], pix[i+3] = byte(r>>8), byte(g>>8), byte(b>>8), byte(a>>8)
			}
		}
	}
	return pix
}

func drawImage(target *image.RGBA, command renderCommand) {
	img, ok := cachedImage(command.Src)
	if !ok || command.Width <= 0 || command.Height <= 0 {
		return
	}
	w, h := int(math.Ceil(command.Width)), int(math.Ceil(command.Height))
	bounds := image.Rect(int(command.X), int(command.Y), int(command.X)+w, int(command.Y)+h).Intersect(clipBounds(target, command.Clip))
	if bounds.Empty() {
		return
	}
	scaled := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.ApproxBiLinear.Scale(scaled, scaled.Bounds(), img, img.Bounds(), xdraw.Src, nil)
	if alpha := parseColor(command.Color).A; alpha < 255 {
		// scaled.Pix is premultiplied: RGB must fade with alpha.
		for index := range scaled.Pix {
			scaled.Pix[index] = uint8(uint32(scaled.Pix[index]) * uint32(alpha) / 255)
		}
	}
	draw.Draw(target, bounds, scaled, bounds.Min.Sub(image.Pt(int(command.X), int(command.Y))), draw.Over)
}
