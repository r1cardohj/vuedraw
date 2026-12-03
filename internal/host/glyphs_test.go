package host

import "testing"

func TestAtlasAllocateShelves(t *testing.T) {
	page := &atlasPage{}
	first, ok := page.allocate(100, 20)
	if !ok || first.x != 0 || first.y != 0 {
		t.Fatalf("first region = %+v ok=%v", first, ok)
	}
	second, ok := page.allocate(100, 24)
	if !ok || second.x != 100 || second.y != 0 {
		t.Fatalf("second region = %+v ok=%v", second, ok)
	}
	wrapped, ok := page.allocate(atlasSize-150, 20)
	if !ok || wrapped.x != 0 || wrapped.y != 24 {
		t.Fatalf("wrapped region = %+v ok=%v", wrapped, ok)
	}
	if _, ok := page.allocate(10, atlasSize); ok {
		t.Fatal("oversized glyph should not fit")
	}
}

func TestAtlasAllocateFullPage(t *testing.T) {
	page := &atlasPage{}
	for i := 0; i < atlasSize/20; i++ {
		if _, ok := page.allocate(atlasSize, 20); !ok {
			t.Fatalf("shelf %d should fit", i)
		}
	}
	if _, ok := page.allocate(10, 10); ok {
		t.Fatal("full page should reject further glyphs")
	}
}

func TestGlyphCachePlaceSpillsToNewPage(t *testing.T) {
	cache := newGlyphCache()
	first, _, ok := cache.place(atlasSize, 20, false)
	if !ok {
		t.Fatal("first place failed")
	}
	for i := 0; i < atlasSize/20; i++ {
		cache.place(atlasSize, 20, false)
	}
	next, _, ok := cache.place(10, 10, false)
	if !ok || next == first {
		t.Fatalf("expected spill to a new page, got %p (first %p)", next, first)
	}
	if len(cache.pages) != 2 {
		t.Fatalf("pages = %d, want 2", len(cache.pages))
	}
}

func TestGlyphCacheEvictLRU(t *testing.T) {
	cache := newGlyphCache()
	oldPage := &atlasPage{}
	newPage := &atlasPage{}
	cache.pages = []*atlasPage{oldPage, newPage}
	oldRegion := atlasRegion{w: 64, h: 64}
	newRegion := atlasRegion{w: 64, h: 64}
	oldEntry := &glyphEntry{page: oldPage, region: oldRegion}
	newEntry := &glyphEntry{page: newPage, region: newRegion}
	cache.entries[glyphKey{char: 'a'}] = oldEntry
	cache.entries[glyphKey{char: 'b'}] = newEntry
	cache.bytes = oldRegion.w*oldRegion.h + newRegion.w*newRegion.h
	cache.touch(oldEntry)
	cache.touch(newEntry)
	cache.touch(oldEntry)

	victim := cache.evictLRU()
	if victim != newPage {
		t.Fatalf("evicted %p, want least recently used %p", victim, newPage)
	}
	if _, ok := cache.entries[glyphKey{char: 'b'}]; ok {
		t.Fatal("evicted page entries should be removed")
	}
	if _, ok := cache.entries[glyphKey{char: 'a'}]; !ok {
		t.Fatal("live page entries should survive")
	}
	if cache.bytes != oldRegion.w*oldRegion.h {
		t.Fatalf("bytes = %d, want %d", cache.bytes, oldRegion.w*oldRegion.h)
	}
	if len(cache.pages) != 1 {
		t.Fatalf("pages = %d, want 1", len(cache.pages))
	}
}
