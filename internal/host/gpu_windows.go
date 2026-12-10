//go:build windows

package host

import (
	"fmt"
	"image"
	"math"
	"sync"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/r1cardohj/vuedraw/internal/text"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

const (
	glColorBufferBit   = 0x00004000
	glDepthTest        = 0x0b71
	glScissorTest      = 0x0c11
	glBlend            = 0x0be2
	glSrcAlpha         = 0x0302
	glOneMinusSrcAlpha = 0x0303
	glArrayBuffer      = 0x8892
	glDynamicDraw      = 0x88e8
	glFloat            = 0x1406
	glTriangles        = 0x0004
	glVertexShader     = 0x8b31
	glFragmentShader   = 0x8b30
	glCompileStatus    = 0x8b81
	glLinkStatus       = 0x8b82
	glTexture2D        = 0x0de1
	glTexture0         = 0x84c0
	glTextureMinFilter = 0x2801
	glTextureMagFilter = 0x2800
	glTextureWrapS     = 0x2802
	glTextureWrapT     = 0x2803
	glClampToEdge      = 0x812f
	glLinear           = 0x2601
	glR8               = 0x8229
	glRed              = 0x1903
	glRGBA             = 0x1907
	glRGBA8            = 0x8058
	glBGRA             = 0x80e1
	glUnsignedByte     = 0x1401
	glUnpackAlignment  = 0x0cf5
	glUnpackRowLength  = 0x0cf2
	glOne              = 1
	glZero             = 0
	glTextureBuffer    = 0x8c1a
	glRGBA32F          = 0x8814
	glFramebuffer      = 0x8d40
	glColorAttachment  = 0x8ce0
)

var (
	openGLLibrary uintptr
	openGLOnce    sync.Once
	openGLErr     error
)

var (
	wglCreateContext           func(uintptr) uintptr
	wglDeleteContext           func(uintptr) bool
	wglMakeCurrent             func(uintptr, uintptr) bool
	wglGetProcAddress          func(*byte) uintptr
	wglCreateContextAttribsARB func(uintptr, uintptr, *int32) uintptr
	wglSwapIntervalEXT         func(int32) bool
	glProcsLoaded              bool
	glScissor                  func(int32, int32, int32, int32)
	glTexSubImage2D            func(uint32, int32, int32, int32, int32, int32, uint32, uint32, uintptr)
	glDeleteTextures           func(int32, *uint32)
	glCreateShader             func(uint32) uint32
	glShaderSource             func(uint32, int32, **byte, *int32)
	glCompileShader            func(uint32)
	glGetShaderiv              func(uint32, uint32, *int32)
	glGetShaderInfoLog         func(uint32, int32, *int32, *byte)
	glCreateProgram            func() uint32
	glAttachShader             func(uint32, uint32)
	glLinkProgram              func(uint32)
	glGetProgramiv             func(uint32, uint32, *int32)
	glGenFramebuffers        func(int32, *uint32)
	glBindFramebuffer        func(uint32, uint32)
	glFramebufferTexture2D   func(uint32, uint32, uint32, uint32, int32)
	glReadPixels             func(int32, int32, int32, int32, uint32, uint32, uintptr)
	glGetProgramInfoLog        func(uint32, int32, *int32, *byte)
	glDeleteShader             func(uint32)
	glUseProgram               func(uint32)
	glGetUniformLocation       func(uint32, *byte) int32
	glUniform2f                func(int32, float32, float32)
	glUniform1f                func(int32, float32)
	glUniform4f                func(int32, float32, float32, float32, float32)
	glUniform1i                func(int32, int32)
	glTexBuffer                func(uint32, uint32, uint32)
	glGenVertexArrays          func(int32, *uint32)
	glBindVertexArray          func(uint32)
	glGenBuffers               func(int32, *uint32)
	glBindBuffer               func(uint32, uint32)
	glBufferData               func(uint32, uintptr, uintptr, uint32)
	glEnableVertexAttribArray  func(uint32)
	glVertexAttribPointer      func(uint32, int32, uint32, bool, int32, uintptr)
	glViewport                 func(int32, int32, int32, int32)
	glClearColor               func(float32, float32, float32, float32)
	glClear                    func(uint32)
	glEnable                   func(uint32)
	glDisable                  func(uint32)
	glBlendFunc                func(uint32, uint32)
	glDrawArrays               func(uint32, int32, int32)
	glGenTextures              func(int32, *uint32)
	glBindTexture              func(uint32, uint32)
	glTexParameteri            func(uint32, uint32, int32)
	glPixelStorei              func(uint32, int32)
	glTexImage2D               func(uint32, int32, int32, int32, int32, int32, uint32, uint32, uintptr)
	glActiveTexture            func(uint32)
)

type pixelFormatDescriptor struct {
	Size           uint16
	Version        uint16
	Flags          uint32
	PixelType      uint8
	ColorBits      uint8
	RedBits        uint8
	RedShift       uint8
	GreenBits      uint8
	GreenShift     uint8
	BlueBits       uint8
	BlueShift      uint8
	AlphaBits      uint8
	AlphaShift     uint8
	AccumBits      uint8
	AccumRedBits   uint8
	AccumGreenBits uint8
	AccumBlueBits  uint8
	AccumAlphaBits uint8
	DepthBits      uint8
	StencilBits    uint8
	AuxBuffers     uint8
	LayerType      uint8
	Reserved       uint8
	LayerMask      uint32
	VisibleMask    uint32
	DamageMask     uint32
}

type gpuContext struct {
	dc              uintptr
	context         uintptr
	program         uint32
	vao             uint32
	vbo             uint32
	viewportUniform int32
	textContrastUniform int32
	textGammaUniform  int32
	subpixelContrastUniform int32
	glyphs          *glyphCache
	renderer        *renderer
	imageTextures   map[string]uint32
	canvas          canvasGLState
}

func ensureOpenGLBase() error {
	openGLOnce.Do(func() {
		opengl, err := syscall.LoadLibrary("opengl32.dll")
		if err != nil {
			openGLErr = err
			return
		}
		openGLLibrary = uintptr(opengl)
		for _, binding := range []struct {
			target any
			name   string
		}{
			{&wglCreateContext, "wglCreateContext"},
			{&wglDeleteContext, "wglDeleteContext"},
			{&wglMakeCurrent, "wglMakeCurrent"},
			{&wglGetProcAddress, "wglGetProcAddress"},
			{&glScissor, "glScissor"},
			{&glTexSubImage2D, "glTexSubImage2D"},
			{&glDeleteTextures, "glDeleteTextures"},
		} {
			purego.RegisterLibFunc(binding.target, uintptr(opengl), binding.name)
		}
	})
	return openGLErr
}

func (gpu *gpuContext) makeCurrent() error {
	if gpu == nil || gpu.dc == 0 || gpu.context == 0 || wglMakeCurrent == nil {
		return fmt.Errorf("OpenGL context unavailable")
	}
	if !wglMakeCurrent(gpu.dc, gpu.context) {
		return fmt.Errorf("wglMakeCurrent failed: %w", syscall.GetLastError())
	}
	return nil
}

func newGPUContext(dc uintptr, renderer *renderer) (*gpuContext, error) {
	if err := ensureOpenGLBase(); err != nil {
		return nil, err
	}
	// Clear any previous window's current context before binding pixel format /
	// creating a new context (avoids flaky multi-window WGL init).
	if wglMakeCurrent != nil {
		wglMakeCurrent(0, 0)
	}

	format := pixelFormatDescriptor{
		Version:     1,
		Flags:       0x00000004 | 0x00000020 | 0x00000001,
		PixelType:   0,
		ColorBits:   32,
		DepthBits:   0,
		StencilBits: 0,
	}
	format.Size = uint16(unsafe.Sizeof(format))
	pixelFormat := choosePixelFormat(dc, &format)
	if pixelFormat == 0 {
		return nil, fmt.Errorf("ChoosePixelFormat failed")
	}
	if setPixelFormat(dc, pixelFormat, &format) == 0 {
		return nil, fmt.Errorf("SetPixelFormat failed")
	}

	legacy := wglCreateContext(dc)
	if legacy == 0 {
		return nil, fmt.Errorf("wglCreateContext failed")
	}
	if !wglMakeCurrent(dc, legacy) {
		return nil, fmt.Errorf("wglMakeCurrent failed")
	}

	context := legacy
	address := wglGetProcAddress(cString("wglCreateContextAttribsARB"))
	if address != 0 {
		purego.RegisterFunc(&wglCreateContextAttribsARB, address)
		attributes := []int32{0x2091, 3, 0x2092, 3, 0x9126, 1, 0}
		if modern := wglCreateContextAttribsARB(dc, 0, &attributes[0]); modern != 0 {
			wglMakeCurrent(0, 0)
			wglDeleteContext(legacy)
			context = modern
			if !wglMakeCurrent(dc, context) {
				return nil, fmt.Errorf("cannot activate OpenGL 3.3 context")
			}
		}
	}

	// GL entry points from wglGetProcAddress are resolved against the first
	// current context and reused for later windows (do not rebind per window).
	if !glProcsLoaded {
		for _, binding := range []struct {
			target any
			name   string
		}{
			{&glCreateShader, "glCreateShader"},
			{&glShaderSource, "glShaderSource"},
			{&glCompileShader, "glCompileShader"},
			{&glGetShaderiv, "glGetShaderiv"},
			{&glGetShaderInfoLog, "glGetShaderInfoLog"},
			{&glCreateProgram, "glCreateProgram"},
			{&glAttachShader, "glAttachShader"},
			{&glLinkProgram, "glLinkProgram"},
			{&glGetProgramiv, "glGetProgramiv"},
			{&glGenFramebuffers, "glGenFramebuffers"},
			{&glBindFramebuffer, "glBindFramebuffer"},
			{&glFramebufferTexture2D, "glFramebufferTexture2D"},
			{&glReadPixels, "glReadPixels"},
			{&glGetProgramInfoLog, "glGetProgramInfoLog"},
			{&glDeleteShader, "glDeleteShader"},
			{&glUseProgram, "glUseProgram"},
			{&glGetUniformLocation, "glGetUniformLocation"},
			{&glUniform2f, "glUniform2f"},
			{&glUniform1f, "glUniform1f"},
			{&glUniform4f, "glUniform4f"},
			{&glUniform1i, "glUniform1i"},
			{&glTexBuffer, "glTexBuffer"},
			{&glGenVertexArrays, "glGenVertexArrays"},
			{&glBindVertexArray, "glBindVertexArray"},
			{&glGenBuffers, "glGenBuffers"},
			{&glBindBuffer, "glBindBuffer"},
			{&glBufferData, "glBufferData"},
			{&glEnableVertexAttribArray, "glEnableVertexAttribArray"},
			{&glVertexAttribPointer, "glVertexAttribPointer"},
			{&glViewport, "glViewport"},
			{&glClearColor, "glClearColor"},
			{&glClear, "glClear"},
			{&glEnable, "glEnable"},
			{&glDisable, "glDisable"},
			{&glBlendFunc, "glBlendFunc"},
			{&glDrawArrays, "glDrawArrays"},
			{&glGenTextures, "glGenTextures"},
			{&glBindTexture, "glBindTexture"},
			{&glTexParameteri, "glTexParameteri"},
			{&glPixelStorei, "glPixelStorei"},
			{&glTexImage2D, "glTexImage2D"},
			{&glActiveTexture, "glActiveTexture"},
		} {
			if err := registerGLFunction(binding.target, binding.name); err != nil {
				return nil, err
			}
		}
		if address := wglGetProcAddress(cString("wglSwapIntervalEXT")); address != 0 {
			purego.RegisterFunc(&wglSwapIntervalEXT, address)
		}
		glProcsLoaded = true
	}
	if wglSwapIntervalEXT != nil {
		wglSwapIntervalEXT(0)
	}

	gpu := &gpuContext{
		dc:       dc,
		context:  context,
		renderer: renderer, imageTextures: make(map[string]uint32),
		glyphs:   newGlyphCache(),
	}
	if err := gpu.initialize(); err != nil {
		return nil, err
	}
	return gpu, nil
}

func registerGLFunction(target any, name string) error {
	address := wglGetProcAddress(cString(name))
	if address == 0 {
		purego.RegisterLibFunc(target, openGLLibrary, name)
		return nil
	}
	purego.RegisterFunc(target, address)
	return nil
}

func cString(value string) *byte {
	bytes := append([]byte(value), 0)
	return &bytes[0]
}

func (gpu *gpuContext) initialize() error {
	program, err := createGPUProgram()
	if err != nil {
		return err
	}
	gpu.program = program
	gpu.viewportUniform = glGetUniformLocation(program, cString("viewport"))
	gpu.textContrastUniform = glGetUniformLocation(program, cString("textContrast"))
	gpu.textGammaUniform = glGetUniformLocation(program, cString("textGamma"))
	gpu.subpixelContrastUniform = glGetUniformLocation(program, cString("subpixelContrast"))
	glGenVertexArrays(1, &gpu.vao)
	glBindVertexArray(gpu.vao)
	glGenBuffers(1, &gpu.vbo)
	glBindBuffer(glArrayBuffer, gpu.vbo)

	stride := int32(unsafe.Sizeof(gpuVertex{}))
	attributes := []struct {
		index  uint32
		size   int32
		offset uintptr
	}{
		{0, 2, 0},
		{1, 2, 2 * 4},
		{2, 4, 4 * 4},
		{3, 4, 8 * 4},
		{4, 1, 12 * 4},
		{5, 4, 13 * 4},
		{6, 4, 17 * 4},
		{7, 4, 21 * 4},
		{8, 4, 25 * 4},
	}
	for _, attribute := range attributes {
		glEnableVertexAttribArray(attribute.index)
		glVertexAttribPointer(attribute.index, attribute.size, glFloat, false, stride, attribute.offset)
	}
	glDisable(glDepthTest)
	glEnable(glBlend)
	glBlendFunc(glSrcAlpha, glOneMinusSrcAlpha)
	return nil
}

func createGPUProgram() (uint32, error) {
	vertexShader, err := compileGPUShader(glVertexShader, gpuVertexShader)
	if err != nil {
		return 0, err
	}
	fragmentShader, err := compileGPUShader(glFragmentShader, gpuFragmentShader)
	if err != nil {
		return 0, err
	}
	program := glCreateProgram()
	glAttachShader(program, vertexShader)
	glAttachShader(program, fragmentShader)
	glLinkProgram(program)
	var status int32
	glGetProgramiv(program, glLinkStatus, &status)
	if status == 0 {
		return 0, fmt.Errorf("link GPU program: %s", programLog(program))
	}
	glDeleteShader(vertexShader)
	glDeleteShader(fragmentShader)
	return program, nil
}

func compileGPUShader(kind uint32, source string) (uint32, error) {
	shader := glCreateShader(kind)
	content := cString(source)
	length := int32(len(source))
	glShaderSource(shader, 1, &content, &length)
	glCompileShader(shader)
	var status int32
	glGetShaderiv(shader, glCompileStatus, &status)
	if status == 0 {
		return 0, fmt.Errorf("compile GPU shader: %s", shaderLog(shader))
	}
	return shader, nil
}

func shaderLog(shader uint32) string {
	var length int32
	glGetShaderiv(shader, 0x8b84, &length)
	if length <= 1 {
		return "unknown shader error"
	}
	buffer := make([]byte, length)
	glGetShaderInfoLog(shader, length, nil, &buffer[0])
	return string(buffer)
}

func programLog(program uint32) string {
	var length int32
	glGetProgramiv(program, 0x8b84, &length)
	if length <= 1 {
		return "unknown program error"
	}
	buffer := make([]byte, length)
	glGetProgramInfoLog(program, length, nil, &buffer[0])
	return string(buffer)
}

func (gpu *gpuContext) render(frame renderFrame) error {
	if err := gpu.makeCurrent(); err != nil {
		return err
	}
	width := max(1, int(math.Ceil(frame.Viewport.Width)))
	height := max(1, int(math.Ceil(frame.Viewport.Height)))
	gpu.renderCanvases(frame.Commands)
	if gpu.renderer.native != nil {
		gpu.renderer.native.BeginFrame()
	}
	glViewport(0, 0, int32(width), int32(height))
	glClearColor(243.0/255, 244.0/255, 246.0/255, 1)
	glClear(glColorBufferBit)
	glUseProgram(gpu.program)
	glUniform2f(gpu.viewportUniform, float32(width), float32(height))
	if gpu.renderer.native != nil {
		tp := gpu.renderer.native.TextParams()
		glUniform1f(gpu.textContrastUniform, tp.Contrast)
		glUniform4f(gpu.textGammaUniform, tp.GammaRatios[0], tp.GammaRatios[1], tp.GammaRatios[2], tp.GammaRatios[3])
		glUniform1f(gpu.subpixelContrastUniform, tp.SubpixelContrast)
	}
	glBindVertexArray(gpu.vao)
	glBindBuffer(glArrayBuffer, gpu.vbo)

	for _, command := range frame.Commands {
		if command.Kind != "text" {
			continue
		}
		if gpu.renderer.native == nil {
			for _, char := range command.Text {
				gpu.ensureGlyph(command, char)
			}
		}
	}
	vertices := make([]gpuVertex, 0, len(frame.Commands)*6)
	ranges := make([]drawRange, 0, len(frame.Commands))
	for _, command := range frame.Commands {
		first := int32(len(vertices))
		switch command.Kind {
		case "rect":
			vertices = append(vertices, quadVertices(command, 0, 0, 1, 1, command.Radius)...)
			ranges = appendDrawRange(ranges, first, 0, command.Clip)
		case "shadow":
			vertices = append(vertices, quadVertices(command, 0, 0, 1, 1, -4)...)
			ranges = appendDrawRange(ranges, first, 0, command.Clip)
		case "image":
			if tex := gpu.imageTexture(command.Src); tex != 0 {
				vertices = append(vertices, quadVertices(command, 0, 0, 1, 1, -2)...)
				ranges = appendDrawRange(ranges, int32(len(vertices)-6), tex, command.Clip)
			}
		case "canvas":
			if tex := gpu.imageTextures[fmt.Sprintf("canvas:%d", command.Owner)]; tex != 0 {
				vertices = append(vertices, quadVertices(command, 0, 0, 1, 1, -2)...)
				ranges = appendDrawRange(ranges, int32(len(vertices)-6), tex, command.Clip)
			}
		case "text":
			if gpu.renderer.native != nil {
				vertices, ranges = gpu.appendNativeText(vertices, ranges, command)
				continue
			}
			penX := command.X
			for _, char := range command.Text {
				entry := gpu.glyphs.entries[gpu.glyphKeyFor(command, char)]
				if entry == nil {
					continue
				}
				gpu.glyphs.touch(entry)
				if !entry.empty {
					quad := renderCommand{
						X:      penX + entry.offsetX,
						Y:      command.Y + entry.offsetY,
						Width:  float64(entry.region.w),
						Height: float64(entry.region.h),
						Color:  command.Color,
					}
					u0 := float64(entry.region.x) / atlasSize
					v0 := float64(entry.region.y) / atlasSize
					u1 := float64(entry.region.x+entry.region.w) / atlasSize
					v1 := float64(entry.region.y+entry.region.h) / atlasSize
					vertices = append(vertices, quadVertices(quad, u0, v0, u1, v1, -1)...)
					ranges = appendDrawRange(ranges, int32(len(vertices)-6), entry.page.texture, command.Clip)
				}
				penX += entry.advance
			}
		}
	}
	if len(vertices) > 0 {
		glBufferData(
			glArrayBuffer,
			uintptr(len(vertices)*int(unsafe.Sizeof(gpuVertex{}))),
			uintptr(unsafe.Pointer(&vertices[0])),
			glDynamicDraw,
		)
		bound := uint32(0)
		for _, r := range ranges {
			if r.texture != 0 && r.texture != bound {
				glBindTexture(glTexture2D, r.texture)
				bound = r.texture
			}
			if r.clip != nil {
				glEnable(glScissorTest)
				x0, y0 := int32(r.clip.X), int32(r.clip.Y)
				x1, y1 := int32(math.Ceil(r.clip.X+r.clip.Width)), int32(math.Ceil(r.clip.Y+r.clip.Height))
				glScissor(x0, int32(height)-y1, x1-x0, y1-y0)
			}
			glDrawArrays(glTriangles, r.first, r.count)
			if r.clip != nil {
				glDisable(glScissorTest)
			}
		}
	}
	if gpu.renderer.native != nil {
		if gpu.renderer.native.Full() {
			gpu.renderer.native.MakeRoom()
			if gpu.renderer.repaint != nil {
				gpu.renderer.repaint()
			}
		}
	}
	swapBuffers(gpu.dc)
	return nil
}

func (gpu *gpuContext) glyphKeyFor(command renderCommand, char rune) glyphKey {
	return glyphKey{
		char: char,
		size: int(math.Round(command.FontSize * 64)),
		face: gpu.renderer.faceForRune(char, command.FontSize, command.FontWeight),
	}
}

func (gpu *gpuContext) ensureGlyph(command renderCommand, char rune) bool {
	key := gpu.glyphKeyFor(command, char)
	if entry, ok := gpu.glyphs.entries[key]; ok {
		gpu.glyphs.touch(entry)
		return false
	}
	face := key.face
	advance, _ := face.GlyphAdvance(char)
	metrics := face.Metrics()
	ascent := metrics.Ascent.Ceil()
	width := advance.Ceil() + 2*glyphPad
	height := ascent + metrics.Descent.Ceil() + 2*glyphPad
	bitmap := image.NewRGBA(image.Rect(0, 0, width, height))
	drawer := font.Drawer{
		Dst:  bitmap,
		Src:  image.White,
		Face: face,
		Dot:  fixed.Point26_6{X: glyphPad * 64, Y: fixed.Int26_6((ascent + glyphPad) * 64)},
	}
	drawer.DrawString(string(char))
	alpha := make([]byte, width*height)
	empty := true
	for index := range alpha {
		alpha[index] = bitmap.Pix[index*4+3]
		if alpha[index] != 0 {
			empty = false
		}
	}
	page, region, ok := gpu.glyphs.place(width, height, false)
	if !ok {
		return false
	}
	if page.texture == 0 {
		glGenTextures(1, &page.texture)
		glBindTexture(glTexture2D, page.texture)
		glTexParameteri(glTexture2D, glTextureMinFilter, glLinear)
		glTexParameteri(glTexture2D, glTextureMagFilter, glLinear)
		glTexParameteri(glTexture2D, glTextureWrapS, glClampToEdge)
		glTexParameteri(glTexture2D, glTextureWrapT, glClampToEdge)
		glPixelStorei(glUnpackAlignment, 1)
		glTexImage2D(glTexture2D, 0, glR8, atlasSize, atlasSize, 0, glRed, glUnsignedByte, 0)
	}
	glBindTexture(glTexture2D, page.texture)
	glPixelStorei(glUnpackAlignment, 1)
	glTexSubImage2D(
		glTexture2D,
		0,
		int32(region.x),
		int32(region.y),
		int32(region.w),
		int32(region.h),
		glRed,
		glUnsignedByte,
		uintptr(unsafe.Pointer(&alpha[0])),
	)
	entry := &glyphEntry{
		page:    page,
		region:  region,
		advance: float64(advance) / 64,
		offsetX: -glyphPad,
		offsetY: float64(-(ascent + glyphPad)),
		empty:   empty,
	}
	gpu.glyphs.entries[key] = entry
	gpu.glyphs.bytes += width * height
	gpu.glyphs.touch(entry)
	for gpu.glyphs.bytes > glyphBudget {
		victim := gpu.glyphs.evictLRU()
		if victim == nil {
			break
		}
		glDeleteTextures(1, &victim.texture)
	}
	return true
}

func (gpu *gpuContext) close() {
	// Bind the owner context before deleting GL names (mygo EGL/GTK), then
	// unbind. Do not assume another window should be restored here — the next
	// present rebinds its own context.
	if gpu.context != 0 && wglMakeCurrent != nil {
		_ = wglMakeCurrent(gpu.dc, gpu.context)
		wglMakeCurrent(0, 0)
		wglDeleteContext(gpu.context)
		gpu.context = 0
	}
}

const gpuVertexShader = `#version 330 core
layout(location=0) in vec2 position;
layout(location=1) in vec2 uv;
layout(location=2) in vec4 color;
layout(location=3) in vec4 rect;
layout(location=4) in float radius;
layout(location=5) in vec4 radii;
layout(location=6) in vec4 border;
layout(location=7) in vec4 borderWidths;
layout(location=8) in vec4 shadow;
uniform vec2 viewport;
out vec2 localPosition;
out vec2 textureUV;
out vec4 fillColor;
out vec4 rectBounds;
out float cornerRadius;
out vec4 cornerRadii;
out vec4 borderInfo;
out vec4 borderWidthsInfo;
out vec4 shadowInfo;
void main() {
  vec2 normalized = position / viewport;
  gl_Position = vec4(normalized.x * 2.0 - 1.0, 1.0 - normalized.y * 2.0, 0.0, 1.0);
  localPosition = position;
  textureUV = uv;
  fillColor = color;
  rectBounds = rect;
  cornerRadius = radius;
  cornerRadii = radii;
  borderInfo = border;
  borderWidthsInfo = borderWidths;
  shadowInfo = shadow;
}
`

const gpuFragmentShader = `#version 330 core
in vec2 localPosition;
in vec2 textureUV;
in vec4 fillColor;
in vec4 rectBounds;
in float cornerRadius;
in vec4 cornerRadii;
in vec4 borderInfo;
in vec4 borderWidthsInfo;
in vec4 shadowInfo;
uniform sampler2D glyphTexture;
uniform float textContrast;
uniform float subpixelContrast;
uniform vec4 textGamma;
out vec4 outputColor;
float textCoverage(float a, vec3 c, float contrast, float boost, vec4 g) {
  float k = contrast * clamp(3.0 - 4.0 * dot(c, vec3(0.30, 0.59, 0.11)), 0.0, 1.0) + boost;
  a = a * (k + 1.0) / (a * k + 1.0);
  float f = dot(c, vec3(0.25, 0.5, 0.25));
  return clamp(a + a * (1.0 - a) * ((g.x * f + g.y) * a + (g.z * f + g.w)), 0.0, 1.0);
}
vec3 subpixelCoverage(vec3 a, vec3 c, float contrast, float boost, vec4 g) {
  float k = contrast * clamp(3.0 - 4.0 * dot(c, vec3(0.30, 0.59, 0.11)), 0.0, 1.0) + boost;
  vec3 v = a * (k + 1.0) / (a * k + 1.0);
  return clamp(v + v * (1.0 - v) * ((g.x * c + g.y) * v + (g.z * c + g.w)), 0.0, 1.0);
}
float roundedBoxDistance(vec2 d, vec2 halfSize, vec4 radii) {
  float radius = d.x < 0.0 ? (d.y < 0.0 ? radii.x : radii.z) : (d.y < 0.0 ? radii.y : radii.w);
  radius = max(0.0, min(radius, min(halfSize.x, halfSize.y)));
  vec2 q = abs(d) - (halfSize - vec2(radius));
  return length(max(q, vec2(0.0))) + min(max(q.x, q.y), 0.0) - radius;
}
void main() {
  if (cornerRadius < -3.5) {
    float blur = max(shadowInfo.z, 0.001);
    float spread = shadowInfo.w;
    vec2 halfSize = rectBounds.zw * 0.5 + vec2(spread);
    vec2 d = localPosition - (rectBounds.xy + rectBounds.zw * 0.5 + shadowInfo.xy);
    float distance = roundedBoxDistance(d, halfSize, cornerRadii + vec4(spread));
    float alpha = 1.0 - smoothstep(-blur * 0.5, blur * 0.5, distance);
    vec2 d0 = localPosition - (rectBounds.xy + rectBounds.zw * 0.5);
    float distance0 = roundedBoxDistance(d0, rectBounds.zw * 0.5, cornerRadii);
    alpha *= smoothstep(-0.5, 0.5, distance0);
    outputColor = vec4(fillColor.rgb, fillColor.a * alpha);
    return;
  }
  if (cornerRadius < 0.0) {
    vec4 texel = texture(glyphTexture, textureUV);
    if (cornerRadius < -2.5) {
      vec3 cov = subpixelCoverage(texel.rgb, fillColor.rgb, subpixelContrast, rectBounds.w, textGamma);
      outputColor = vec4(mix(rectBounds.rgb, fillColor.rgb, cov), 1.0);
      return;
    }
    if (cornerRadius < -1.5) {
      outputColor = vec4(texel.rgb / max(texel.a, 0.004), texel.a * fillColor.a);
    } else {
      outputColor = vec4(fillColor.rgb, fillColor.a * textCoverage(texel.r, fillColor.rgb, textContrast, rectBounds.w, textGamma));
    }
    return;
  }
  vec2 center = rectBounds.xy + rectBounds.zw * 0.5;
  vec2 d = localPosition - center;
  float radius = d.x < 0.0 ? (d.y < 0.0 ? cornerRadii.x : cornerRadii.z) : (d.y < 0.0 ? cornerRadii.y : cornerRadii.w);
  radius = min(radius, min(rectBounds.z, rectBounds.w) * 0.5);
  vec2 q = abs(d) - (rectBounds.zw * 0.5 - vec2(radius));
  float distance = length(max(q, vec2(0.0))) + min(max(q.x, q.y), 0.0) - radius;
  float alpha = 1.0 - smoothstep(-0.5, 0.5, distance);
  vec4 bw = borderWidthsInfo;
  if (bw.x + bw.y + bw.z + bw.w > 0.0) {
    float innerRadius = d.x < 0.0 ? (d.y < 0.0 ? max(0.0, radius - max(bw.x, bw.w)) : max(0.0, radius - max(bw.z, bw.w))) : (d.y < 0.0 ? max(0.0, radius - max(bw.x, bw.y)) : max(0.0, radius - max(bw.z, bw.y)));
    vec2 di = d - vec2((bw.w - bw.y) * 0.5, (bw.x - bw.z) * 0.5);
    vec2 halfInner = rectBounds.zw * 0.5 - vec2((bw.w + bw.y) * 0.5, (bw.x + bw.z) * 0.5);
    vec2 qi = abs(di) - (halfInner - vec2(innerRadius));
    float distanceInner = length(max(qi, vec2(0.0))) + min(max(qi.x, qi.y), 0.0) - innerRadius;
    float inner = 1.0 - smoothstep(-0.5, 0.5, distanceInner);
    float ring = max(alpha - inner, 0.0) * borderInfo.w;
    float outAlpha = ring + fillColor.a * inner;
    vec3 col = borderInfo.rgb * ring + fillColor.rgb * fillColor.a * inner;
    outputColor = vec4(col / max(outAlpha, 0.004), outAlpha);
    return;
  }
  outputColor = vec4(fillColor.rgb, fillColor.a * alpha);
}
`

func (gpu *gpuContext) ensureNativeGlyph(command renderCommand, g text.Glyph, gi text.GlyphImage, subX int, shade text.Shade) *glyphEntry {
	key := nativeGlyphKey(command, g, 1, subX, shade)
	if entry, ok := gpu.glyphs.entries[key]; ok && !(entry.empty && gi.OK) {
		gpu.glyphs.touch(entry)
		return entry
	}
	pix, colored, subpixel := nativeGlyphPixels(gpu.renderer, gi)
	if len(pix) == 0 {
		entry := &glyphEntry{empty: true, advance: float64(g.Advance)}
		gpu.glyphs.entries[key] = entry
		return entry
	}
	w, h := int(gi.W), int(gi.H)
	var page *atlasPage
	var region atlasRegion
	if colored {
		// Color glyphs get their own texture, created with their pixels:
		// atlas sub-rect uploads of RGBA shear on some Windows GL stacks.
		page = &atlasPage{color: true, penX: atlasSize, shelfY: atlasSize}
		region = atlasRegion{x: 0, y: 0, w: w, h: h}
		glGenTextures(1, &page.texture)
		glBindTexture(glTexture2D, page.texture)
		glTexParameteri(glTexture2D, glTextureMinFilter, glLinear)
		glTexParameteri(glTexture2D, glTextureMagFilter, glLinear)
		glTexParameteri(glTexture2D, glTextureWrapS, glClampToEdge)
		glTexParameteri(glTexture2D, glTextureWrapT, glClampToEdge)
		for i := 0; i+3 < len(pix); i += 4 {
			pix[i], pix[i+2] = pix[i+2], pix[i]
		}
		unpackPixels(w*4, 4)
		glTexImage2D(glTexture2D, 0, glRGBA8, int32(w), int32(h), 0, glBGRA, glUnsignedByte, uintptr(unsafe.Pointer(&pix[0])))
		unpackReset()
		gpu.glyphs.pages = append(gpu.glyphs.pages, page)
	} else {
		var ok bool
		page, region, ok = gpu.glyphs.place(w, h, false)
		if !ok {
			return nil
		}
		if page.texture == 0 {
			glGenTextures(1, &page.texture)
			glBindTexture(glTexture2D, page.texture)
			glTexParameteri(glTexture2D, glTextureMinFilter, glLinear)
			glTexParameteri(glTexture2D, glTextureMagFilter, glLinear)
			glTexParameteri(glTexture2D, glTextureWrapS, glClampToEdge)
			glTexParameteri(glTexture2D, glTextureWrapT, glClampToEdge)
			glPixelStorei(glUnpackAlignment, 1)
			glTexImage2D(glTexture2D, 0, glR8, atlasSize, atlasSize, 0, glRed, glUnsignedByte, 0)
		}
		glBindTexture(glTexture2D, page.texture)
		unpackPixels(w, 1)
		glTexSubImage2D(
			glTexture2D,
			0,
			int32(region.x),
			int32(region.y),
			int32(w),
			int32(h),
			glRed,
			glUnsignedByte,
			uintptr(unsafe.Pointer(&pix[0])),
		)
		unpackReset()
	}
	entry := &glyphEntry{
		page:    page,
		region:  region,
		advance: float64(g.Advance),
		offsetX: float64(gi.Left),
		offsetY: float64(gi.Top),
		colored: colored,
		subpixel: subpixel,
		thin: gi.Thin,
	}
	gpu.glyphs.entries[key] = entry
	gpu.glyphs.bytes += len(pix)
	gpu.glyphs.touch(entry)
	for gpu.glyphs.bytes > glyphBudget {
		victim := gpu.glyphs.evictLRU()
		if victim == nil {
			break
		}
		glDeleteTextures(1, &victim.texture)
	}
	return entry
}

func (gpu *gpuContext) imageTexture(src string) uint32 {
	if id, ok := gpu.imageTextures[src]; ok {
		return id
	}
	img, ok := cachedImage(src)
	if !ok {
		return 0
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	pix := imagePixels(img, b, true)
	var tex uint32
	glGenTextures(1, &tex)
	glBindTexture(glTexture2D, tex)
	glTexParameteri(glTexture2D, glTextureMinFilter, glLinear)
	glTexParameteri(glTexture2D, glTextureMagFilter, glLinear)
	glTexParameteri(glTexture2D, glTextureWrapS, glClampToEdge)
	glTexParameteri(glTexture2D, glTextureWrapT, glClampToEdge)
	unpackPixels(w*4, 4)
	glTexImage2D(glTexture2D, 0, glRGBA8, int32(w), int32(h), 0, glBGRA, glUnsignedByte, uintptr(unsafe.Pointer(&pix[0])))
	unpackReset()
	gpu.imageTextures[src] = tex
	return tex
}

func (gpu *gpuContext) evictImage(src string) {
	// mygo GTK pattern: bind this window's context before any GL call.
	if err := gpu.makeCurrent(); err != nil {
		return
	}
	if tex, ok := gpu.imageTextures[src]; ok {
		glDeleteTextures(1, &tex)
		delete(gpu.imageTextures, src)
	}
	delete(gpu.canvas.versions, src)
	delete(gpu.canvas.sizes, src)
}

func (gpu *gpuContext) refreshImage(src string, region image.Rectangle) {
	if err := gpu.makeCurrent(); err != nil {
		return
	}
	tex, ok := gpu.imageTextures[src]
	if !ok {
		return
	}
	img, ok := cachedImage(src)
	if !ok {
		return
	}
	rect := region.Intersect(img.Bounds())
	if rect.Empty() {
		return
	}
	w, h := rect.Dx(), rect.Dy()
	pix := imagePixels(img, rect, true)
	glBindTexture(glTexture2D, tex)
	unpackPixels(w*4, 4)
	glTexSubImage2D(glTexture2D, 0, int32(rect.Min.X), int32(rect.Min.Y), int32(w), int32(h), glBGRA, glUnsignedByte, uintptr(unsafe.Pointer(&pix[0])))
	unpackReset()
}

func (gpu *gpuContext) appendNativeText(vertices []gpuVertex, ranges []drawRange, command renderCommand) ([]gpuVertex, []drawRange) {
	r := gpu.renderer
	params := text.Params{Text: command.Text, Style: textStyle(command.FontSize, command.FontWeight, command.LineHeight), KeepSpaces: true}
	if command.Width > 0 {
		params.Width = float32(command.Width)
	}
	params.Spans = spansFromJSON(command.Spans)
	layout := r.native.Layout(params)
	if len(layout.Lines) == 0 {
		return vertices, ranges
	}
	spans := text.DecodeSpans(params.Spans)
	js := jsonSpansOf(command.Spans)
	offsetY := command.Y - float64(layout.Lines[0].Baseline)
	clipTop, clipBottom := 0.0, gpu.renderer.viewport.Height
	if command.Clip != nil {
		clipTop = command.Clip.Y
		clipBottom = command.Clip.Y + command.Clip.Height
	}
	for li := range layout.Lines {
		line := &layout.Lines[li]
		if !textLineVisible(line, offsetY, clipTop, clipBottom) {
			continue
		}
		for _, box := range spanBoxCommands(command, line, spans, offsetY) {
			vertices = append(vertices, quadVertices(box, 0, 0, 1, 1, box.Radius)...)
			ranges = appendDrawRange(ranges, int32(len(vertices)-6), 0, command.Clip)
		}
		baseline := float64(r.native.Baseline(float32(offsetY + float64(line.Baseline))))
		for _, g := range line.Glyphs {
			if g.Object {
				continue
			}
			pen := command.X + float64(g.X)
			gcolor := command.Color
			if s := spanColor(spans, g); s != "" {
				gcolor = s
			}
			clr := parseColor(gcolor)
			shade := text.ShadeOf(clr.R, clr.G, clr.B)
			gi := r.native.Glyph(g.Font, g.ID, 1, float32(pen), shade, command.Opaque, true)
			entry := gpu.ensureNativeGlyph(command, g, gi, nativeGlyphPhase(r, g.Font, 1, float32(pen), command.Opaque), shade)
			if entry == nil || entry.empty {
				continue
			}
			gpu.glyphs.touch(entry)
			quad := renderCommand{
				X:      math.Floor(pen) + float64(gi.Left),
				Y:      baseline + entry.offsetY,
				Width:  float64(entry.region.w),
				Height: float64(entry.region.h),
				Color:  gcolor,
			}
			u0, v0, u1, v1 := 0.0, 0.0, 1.0, 1.0
			if !entry.colored {
				u0 = float64(entry.region.x) / atlasSize
				v0 = float64(entry.region.y) / atlasSize
				u1 = float64(entry.region.x+entry.region.w) / atlasSize
				v1 = float64(entry.region.y+entry.region.h) / atlasSize
			}
			radius := -1.0
			if entry.subpixel {
				radius = -3.0
			} else if entry.colored {
				radius = -2.0
			}
			vs := quadVertices(quad, u0, v0, u1, v1, radius)
			if entry.subpixel {
				bg := parseColor(glyphBackground(command, g, spans))
				for i := range vs {
					vs[i].Rect = [4]float32{float32(bg.R) / 255, float32(bg.G) / 255, float32(bg.B) / 255, 1}
				}
			}
			boost := float32(0)
			if entry.thin {
				boost = 0.5
			}
			for i := range vs {
				vs[i].Rect[3] = boost
			}
			vertices = append(vertices, vs...)
			ranges = appendDrawRange(ranges, int32(len(vertices)-6), entry.page.texture, command.Clip)
		}
		// Decorations after glyphs so strikethrough stays visible over ink.
		for _, u := range r.underlineStrokes(command, layout, li, js, offsetY, 1) {
			quad := renderCommand{
				X: float64(u.stroke.X0), Y: float64(u.stroke.Top),
				Width: float64(u.stroke.X1 - u.stroke.X0), Height: float64(u.stroke.Bottom - u.stroke.Top),
				Color: u.color,
			}
			vertices = append(vertices, quadVertices(quad, 0, 0, 1, 1, 0)...)
			ranges = appendDrawRange(ranges, int32(len(vertices)-6), 0, command.Clip)
		}
	}
	return vertices, ranges
}

// unpackPixels sets the layout pixel uploads read: rows of stride bytes.
func unpackPixels(stride, bpp int) {
	glPixelStorei(glUnpackAlignment, 1)
	glPixelStorei(glUnpackRowLength, int32(stride/bpp))
}

func unpackReset() {
	glPixelStorei(glUnpackAlignment, 4)
	glPixelStorei(glUnpackRowLength, 0)
}
