package host

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/r1cardohj/vuedraw/internal/svg"
)

// svgRegistry holds parsed SVG documents for Icon nodes. Docs are never
// evicted: icons are part of the app and few.
var svgRegistry = struct {
	sync.Mutex
	next  atomic.Uint64
	docs  map[uint64]*svg.Doc
	masks map[iconMaskKey][]byte
}{
	docs:  map[uint64]*svg.Doc{},
	masks: map[iconMaskKey][]byte{},
}

type iconMaskKey struct {
	id   uint64
	w, h int
}

// parseSvg parses an SVG document once and returns its registry id and
// intrinsic size (from width/height or viewBox).
func parseSvg(data string) (id uint64, w, h float64, err error) {
	doc, err := svg.ParseBasic([]byte(data))
	if err != nil {
		return 0, 0, 0, err
	}
	iw, ih := doc.Size()
	if iw <= 0 {
		iw = 24
	}
	if ih <= 0 {
		ih = 24
	}
	id = svgRegistry.next.Add(1)
	svgRegistry.Lock()
	svgRegistry.docs[id] = doc
	svgRegistry.Unlock()
	return id, iw, ih, nil
}

// resetIconMasks drops device-pixel icon masks and tinted bitmaps so the
// next frame regenerates them at the current display scale.
func resetIconMasks() {
	svgRegistry.Lock()
	clear(svgRegistry.masks)
	svgRegistry.Unlock()
	images.Lock()
	for key := range images.m {
		if len(key) >= 5 && key[:5] == "icon:" {
			delete(images.m, key)
		}
	}
	images.Unlock()
}

// ensureIconMask rasterizes the SVG to a device-pixel alpha mask, cached
// without color so tinting stays cheap (mygo Painter.Icon).
func ensureIconMask(id uint64, w, h int) ([]byte, bool) {
	if w <= 0 || h <= 0 || w > 4096 || h > 4096 {
		return nil, false
	}
	key := iconMaskKey{id: id, w: w, h: h}
	svgRegistry.Lock()
	if mask, ok := svgRegistry.masks[key]; ok {
		svgRegistry.Unlock()
		return mask, true
	}
	doc := svgRegistry.docs[id]
	svgRegistry.Unlock()
	if doc == nil {
		return nil, false
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	doc.Draw(img, svg.Options{Current: color.NRGBA{A: 255}})
	mask := make([]byte, w*h)
	for i := range mask {
		mask[i] = img.Pix[i*4+3]
	}
	svgRegistry.Lock()
	svgRegistry.masks[key] = mask
	svgRegistry.Unlock()
	return mask, true
}

// iconBitmapKey identifies a tinted icon bitmap in the image cache.
func iconBitmapKey(id uint64, w, h int, color string) string {
	return fmt.Sprintf("icon:%d:%dx%d:%s", id, w, h, color)
}

// ensureIconBitmap builds a premultiplied RGBA icon from the cached alpha
// mask, tinted with color, and stores it in the image cache.
func ensureIconBitmap(id uint64, w, h int, colorStr string) (string, bool) {
	key := iconBitmapKey(id, w, h, colorStr)
	if _, ok := cachedImage(key); ok {
		return key, true
	}
	mask, ok := ensureIconMask(id, w, h)
	if !ok {
		return "", false
	}
	clr := parseColor(colorStr)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, a := range mask {
		if a == 0 {
			continue
		}
		oa := uint32(a) * uint32(clr.A) / 255
		img.Pix[i*4+0] = uint8(uint32(clr.R) * oa / 255)
		img.Pix[i*4+1] = uint8(uint32(clr.G) * oa / 255)
		img.Pix[i*4+2] = uint8(uint32(clr.B) * oa / 255)
		img.Pix[i*4+3] = uint8(oa)
	}
	images.Lock()
	images.m[key] = img
	images.Unlock()
	return key, true
}

// prepareIcons rasterizes icon commands into tinted bitmaps at display
// scale and rewrites them as image commands, matching prepareCanvases.
func (r *renderer) prepareIcons(commands []renderCommand) {
	scale := r.scale
	if scale <= 0 {
		scale = 1
	}
	for index := range commands {
		command := &commands[index]
		if command.Kind != "icon" {
			continue
		}
		id, err := strconv.ParseUint(command.Src, 10, 64)
		if err != nil || id == 0 {
			command.Kind = ""
			continue
		}
		dw := int(math.Ceil(command.Width * scale))
		dh := int(math.Ceil(command.Height * scale))
		if dw < 1 {
			dw = 1
		}
		if dh < 1 {
			dh = 1
		}
		colorStr := command.Color
		if colorStr == "" {
			colorStr = "#374151"
		}
		src, ok := ensureIconBitmap(id, dw, dh, colorStr)
		if !ok {
			command.Kind = ""
			continue
		}
		if r.refreshImage != nil {
			if img, ok := cachedImage(src); ok {
				r.refreshImage(src, img.Bounds())
			}
		}
		command.Kind = "image"
		command.Src = src
		// Image draw uses Color.A as opacity; RGB is ignored. Keep alpha.
		command.Color = "#ffffffff"
	}
}

// drawIcon tints a cached alpha mask directly onto the CPU target. Used
// when prepareIcons has not rewritten the command (tests / fallback).
func drawIcon(target *image.RGBA, command renderCommand, scale float64) {
	if scale <= 0 {
		scale = 1
	}
	id, err := strconv.ParseUint(command.Src, 10, 64)
	if err != nil {
		return
	}
	dw := int(math.Ceil(command.Width * scale))
	dh := int(math.Ceil(command.Height * scale))
	mask, ok := ensureIconMask(id, dw, dh)
	if !ok {
		return
	}
	clr := parseColor(command.Color)
	if clr.A == 0 {
		return
	}
	bounds := image.Rect(
		int(math.Round(command.X)),
		int(math.Round(command.Y)),
		int(math.Round(command.X+command.Width)),
		int(math.Round(command.Y+command.Height)),
	).Intersect(clipBounds(target, command.Clip))
	if bounds.Empty() {
		return
	}
	// Scale mask into the logical destination when scale != 1 by nearest
	// sampling; prepareIcons is the preferred path for retina.
	for py := bounds.Min.Y; py < bounds.Max.Y; py++ {
		sy := int(float64(py-int(math.Round(command.Y))) * float64(dh) / command.Height)
		if sy < 0 {
			sy = 0
		}
		if sy >= dh {
			sy = dh - 1
		}
		for px := bounds.Min.X; px < bounds.Max.X; px++ {
			sx := int(float64(px-int(math.Round(command.X))) * float64(dw) / command.Width)
			if sx < 0 {
				sx = 0
			}
			if sx >= dw {
				sx = dw - 1
			}
			a := mask[sy*dw+sx]
			if a == 0 {
				continue
			}
			oa := uint32(a) * uint32(clr.A) / 255
			src := color.NRGBA{
				R: uint8(uint32(clr.R) * oa / 255),
				G: uint8(uint32(clr.G) * oa / 255),
				B: uint8(uint32(clr.B) * oa / 255),
				A: uint8(oa),
			}
			dst := target.PixOffset(px, py)
			blendNRGBA(target.Pix[dst:dst+4], src)
		}
	}
}
