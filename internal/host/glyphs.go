package host

import (
	"golang.org/x/image/font"

	"github.com/r1cardohj/vuedraw/internal/text"
)

const (
	glyphPad    = 1
	atlasSize   = 1024
	glyphBudget = 8 << 20
)

type atlasRegion struct {
	x, y, w, h int
}

type atlasPage struct {
	texture  uint32
	color    bool
	penX     int
	shelfY   int
	shelfH   int
	lastUsed uint64
}

func (p *atlasPage) allocate(w, h int) (atlasRegion, bool) {
	if w > atlasSize || h > atlasSize {
		return atlasRegion{}, false
	}
	if p.penX+w > atlasSize {
		p.shelfY += p.shelfH
		p.penX = 0
		p.shelfH = 0
	}
	if p.shelfY+h > atlasSize {
		return atlasRegion{}, false
	}
	region := atlasRegion{x: p.penX, y: p.shelfY, w: w, h: h}
	p.penX += w
	if h > p.shelfH {
		p.shelfH = h
	}
	return region, true
}

type glyphKey struct {
	char       rune
	size       int
	face       font.Face
	nativeFont *text.Font
	nativeID   uint32
	nativeSubX int
	nativeLCD  bool
	nativeShade text.Shade
}

type glyphEntry struct {
	page     *atlasPage
	region   atlasRegion
	advance  float64
	offsetX  float64
	offsetY  float64
	empty    bool
	colored  bool
	subpixel bool
	thin     bool
	lastUsed uint64
}

type glyphCache struct {
	entries map[glyphKey]*glyphEntry
	pages   []*atlasPage
	bytes   int
	clock   uint64
}

func newGlyphCache() *glyphCache {
	return &glyphCache{entries: make(map[glyphKey]*glyphEntry)}
}

func (c *glyphCache) touch(entry *glyphEntry) {
	c.clock++
	entry.lastUsed = c.clock
	if entry.page != nil {
		entry.page.lastUsed = c.clock
	}
}

func (c *glyphCache) place(w, h int, color bool) (*atlasPage, atlasRegion, bool) {
	for _, page := range c.pages {
		if page.color != color {
			continue
		}
		if region, ok := page.allocate(w, h); ok {
			return page, region, true
		}
	}
	page := &atlasPage{color: color}
	region, ok := page.allocate(w, h)
	if !ok {
		return nil, atlasRegion{}, false
	}
	c.pages = append(c.pages, page)
	return page, region, true
}

func (c *glyphCache) evictLRU() *atlasPage {
	var victim *atlasPage
	for _, page := range c.pages {
		if victim == nil || page.lastUsed < victim.lastUsed {
			victim = page
		}
	}
	if victim == nil {
		return nil
	}
	kept := c.pages[:0]
	for _, page := range c.pages {
		if page != victim {
			kept = append(kept, page)
		}
	}
	c.pages = kept
	for key, entry := range c.entries {
		if entry.page == victim {
			delete(c.entries, key)
			c.bytes -= entry.region.w * entry.region.h
		}
	}
	return victim
}
