package host

import (
	"image"
	"os"
	"path/filepath"
	"runtime"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

type textRun struct {
	text string
	face font.Face
}

func systemFontCandidates() (regular []string, bold []string) {
	switch runtime.GOOS {
	case "windows":
		windir := os.Getenv("WINDIR")
		if windir == "" {
			windir = `C:\Windows`
		}
		dir := filepath.Join(windir, "Fonts")
		regular = []string{"msyh.ttc", "simsun.ttc", "simhei.ttf", "Deng.ttf", "simkai.ttf", "mingliu.ttc"}
		bold = []string{"msyhbd.ttc", "Dengb.ttf", "simhei.ttf"}
		for i, name := range regular {
			regular[i] = filepath.Join(dir, name)
		}
		for i, name := range bold {
			bold[i] = filepath.Join(dir, name)
		}
	case "darwin":
		regular = []string{
			"/System/Library/Fonts/PingFang.ttc",
			"/System/Library/Fonts/STHeiti Light.ttc",
			"/System/Library/Fonts/Hiragino Sans GB.ttc",
		}
		bold = regular
	default:
		regular = []string{
			"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/noto-cjk/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/google-noto-cjk/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/truetype/wqy/wqy-microhei.ttc",
			"/usr/share/fonts/wenquanyi/wqy-microhei/wqy-microhei.ttc",
		}
		bold = []string{
			"/usr/share/fonts/opentype/noto/NotoSansCJK-Bold.ttc",
			"/usr/share/fonts/noto-cjk/NotoSansCJK-Bold.ttc",
			"/usr/share/fonts/google-noto-cjk/NotoSansCJK-Bold.ttc",
		}
	}
	return regular, bold
}

func (r *renderer) loadFallbacks() {
	if r.fallbacksLoaded {
		return
	}
	r.fallbacksLoaded = true
	regularPaths, boldPaths := systemFontCandidates()
	// Load candidates lazily: only the first usable font is read into memory.
	for _, path := range regularPaths {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if parsed := r.parseFont(data, filepath.Ext(path) == ".ttc"); len(parsed) > 0 {
			r.fallbackRegular = parsed
			break
		}
	}
	for _, path := range boldPaths {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if parsed := r.parseFont(data, filepath.Ext(path) == ".ttc"); len(parsed) > 0 {
			r.fallbackBold = parsed
			break
		}
	}
	if len(r.fallbackBold) == 0 {
		r.fallbackBold = r.fallbackRegular
	}
}

// parseFont retains the raw bytes because sfnt reads glyph data lazily.
func (r *renderer) parseFont(data []byte, collection bool) []*opentype.Font {
	var parsed *opentype.Font
	var err error
	if collection {
		var col *opentype.Collection
		col, err = opentype.ParseCollection(data)
		if err == nil && col.NumFonts() > 0 {
			parsed, err = col.Font(0)
		}
	} else {
		parsed, err = opentype.Parse(data)
	}
	if err != nil || parsed == nil {
		return nil
	}
	r.fallbackData = append(r.fallbackData, data)
	return []*opentype.Font{parsed}
}

func fontHasGlyph(source *opentype.Font, r rune) bool {
	var buf sfnt.Buffer
	index, err := source.GlyphIndex(&buf, r)
	return err == nil && index != 0
}

func (r *renderer) fallbackFace(source *opentype.Font, fontSize float64) font.Face {
	key := int(fontSize * 64)
	if faces, ok := r.fallbackFaces[source]; ok {
		if face, ok := faces[key]; ok {
			return face
		}
	}
	face, err := opentype.NewFace(source, &opentype.FaceOptions{
		Size:    fontSize,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil
	}
	if r.fallbackFaces[source] == nil {
		r.fallbackFaces[source] = make(map[int]font.Face)
	}
	r.fallbackFaces[source][key] = face
	return face
}

func (r *renderer) faceForRune(char rune, fontSize float64, weight any) font.Face {
	primary := r.face(fontSize, weight)
	source := r.regular
	if fontWeightValue(weight) >= 600 {
		source = r.semiBold
	}
	if fontHasGlyph(source, char) {
		return primary
	}
	r.loadFallbacks()
	fallbacks := r.fallbackRegular
	if fontWeightValue(weight) >= 600 {
		fallbacks = r.fallbackBold
	}
	for _, candidate := range fallbacks {
		if fontHasGlyph(candidate, char) {
			if face := r.fallbackFace(candidate, fontSize); face != nil {
				return face
			}
		}
	}
	return primary
}

func (r *renderer) textRuns(text string, fontSize float64, weight any) []textRun {
	var runs []textRun
	var current textRun
	for _, char := range text {
		face := r.faceForRune(char, fontSize, weight)
		if current.face == face {
			current.text += string(char)
			continue
		}
		if current.face != nil {
			runs = append(runs, current)
		}
		current = textRun{text: string(char), face: face}
	}
	if current.face != nil {
		runs = append(runs, current)
	}
	return runs
}

func measureRuns(runs []textRun) (width, ascent, descent fixed.Int26_6) {
	for _, run := range runs {
		for _, char := range run.text {
			advance, _ := run.face.GlyphAdvance(char)
			width += advance
		}
		metrics := run.face.Metrics()
		if metrics.Ascent > ascent {
			ascent = metrics.Ascent
		}
		if metrics.Descent > descent {
			descent = metrics.Descent
		}
	}
	return width, ascent, descent
}

func drawRuns(dst *image.RGBA, src image.Image, runs []textRun, dot fixed.Point26_6) {
	for _, run := range runs {
		for _, char := range run.text {
			drawer := font.Drawer{Dst: dst, Src: src, Face: run.face, Dot: dot}
			drawer.DrawString(string(char))
			advance, _ := run.face.GlyphAdvance(char)
			dot.X += advance
		}
	}
}
