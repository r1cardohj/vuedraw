//go:build windows

package host

import (
	"fmt"
	"image"
	"math"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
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
	glUnsignedByte     = 0x1401
	glUnpackAlignment  = 0x0cf5
)

var openGLLibrary uintptr

var (
	wglCreateContext           func(uintptr) uintptr
	wglDeleteContext           func(uintptr) bool
	wglMakeCurrent             func(uintptr, uintptr) bool
	wglGetProcAddress          func(*byte) uintptr
	wglCreateContextAttribsARB func(uintptr, uintptr, *int32) uintptr
	wglSwapIntervalEXT         func(int32) bool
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
	glGetProgramInfoLog        func(uint32, int32, *int32, *byte)
	glDeleteShader             func(uint32)
	glUseProgram               func(uint32)
	glGetUniformLocation       func(uint32, *byte) int32
	glUniform2f                func(int32, float32, float32)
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

type gpuVertex struct {
	Position [2]float32
	UV       [2]float32
	Color    [4]float32
	Rect     [4]float32
	Radius   float32
}

type gpuContext struct {
	dc              uintptr
	context         uintptr
	program         uint32
	vao             uint32
	vbo             uint32
	viewportUniform int32
	glyphs          *glyphCache
	renderer        *renderer
}

func newGPUContext(dc uintptr, renderer *renderer) (*gpuContext, error) {
	opengl, err := syscall.LoadLibrary("opengl32.dll")
	if err != nil {
		return nil, err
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
		{&glGetProgramInfoLog, "glGetProgramInfoLog"},
		{&glDeleteShader, "glDeleteShader"},
		{&glUseProgram, "glUseProgram"},
		{&glGetUniformLocation, "glGetUniformLocation"},
		{&glUniform2f, "glUniform2f"},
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
		wglSwapIntervalEXT(0)
	}

	gpu := &gpuContext{
		dc:       dc,
		context:  context,
		renderer: renderer,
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

type drawRange struct {
	first   int32
	count   int32
	texture uint32
	clip    *clipRect
}

func sameClip(left, right *clipRect) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}

func appendDrawRange(ranges []drawRange, first int32, texture uint32, clip *clipRect) []drawRange {
	if len(ranges) > 0 {
		last := &ranges[len(ranges)-1]
		if last.texture == texture && sameClip(last.clip, clip) && last.first+last.count == first {
			last.count += 6
			return ranges
		}
	}
	return append(ranges, drawRange{first: first, count: 6, texture: texture, clip: clip})
}

func (gpu *gpuContext) render(frame renderFrame) error {
	width := max(1, int(math.Ceil(frame.Viewport.Width)))
	height := max(1, int(math.Ceil(frame.Viewport.Height)))
	glViewport(0, 0, int32(width), int32(height))
	glClearColor(243.0/255, 244.0/255, 246.0/255, 1)
	glClear(glColorBufferBit)
	glUseProgram(gpu.program)
	glUniform2f(gpu.viewportUniform, float32(width), float32(height))
	glBindVertexArray(gpu.vao)
	glBindBuffer(glArrayBuffer, gpu.vbo)

	for _, command := range frame.Commands {
		if command.Kind != "text" {
			continue
		}
		for _, char := range command.Text {
			gpu.ensureGlyph(command, char)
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
		case "text":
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
				glScissor(int32(r.clip.X), int32(height)-int32(r.clip.Y+r.clip.Height), int32(r.clip.Width), int32(r.clip.Height))
			}
			glDrawArrays(glTriangles, r.first, r.count)
			if r.clip != nil {
				glDisable(glScissorTest)
			}
		}
	}
	swapBuffers(gpu.dc)
	return nil
}

func quadVertices(command renderCommand, u0, v0, u1, v1 float64, radius float64) []gpuVertex {
	corners := [][2]float64{
		{command.X, command.Y},
		{command.X + command.Width, command.Y},
		{command.X + command.Width, command.Y + command.Height},
		{command.X, command.Y},
		{command.X + command.Width, command.Y + command.Height},
		{command.X, command.Y + command.Height},
	}
	uv := [][2]float64{{u0, v0}, {u1, v0}, {u1, v1}, {u0, v0}, {u1, v1}, {u0, v1}}
	clr := parseColor(command.Color)
	color := [4]float32{
		float32(clr.R) / 255,
		float32(clr.G) / 255,
		float32(clr.B) / 255,
		float32(clr.A) / 255,
	}
	vertices := make([]gpuVertex, 0, 6)
	for index, position := range corners {
		vertices = append(vertices, gpuVertex{
			Position: [2]float32{float32(position[0]), float32(position[1])},
			UV:       [2]float32{float32(uv[index][0]), float32(uv[index][1])},
			Color:    color,
			Rect: [4]float32{
				float32(command.X),
				float32(command.Y),
				float32(command.Width),
				float32(command.Height),
			},
			Radius: float32(radius),
		})
	}
	return vertices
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
	page, region, ok := gpu.glyphs.place(width, height)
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
	wglMakeCurrent(0, 0)
	if gpu.context != 0 {
		wglDeleteContext(gpu.context)
	}
}

const gpuVertexShader = `#version 330 core
layout(location=0) in vec2 position;
layout(location=1) in vec2 uv;
layout(location=2) in vec4 color;
layout(location=3) in vec4 rect;
layout(location=4) in float radius;
uniform vec2 viewport;
out vec2 localPosition;
out vec2 textureUV;
out vec4 fillColor;
out vec4 rectBounds;
out float cornerRadius;
void main() {
  vec2 normalized = position / viewport;
  gl_Position = vec4(normalized.x * 2.0 - 1.0, 1.0 - normalized.y * 2.0, 0.0, 1.0);
  localPosition = position;
  textureUV = uv;
  fillColor = color;
  rectBounds = rect;
  cornerRadius = radius;
}
`

const gpuFragmentShader = `#version 330 core
in vec2 localPosition;
in vec2 textureUV;
in vec4 fillColor;
in vec4 rectBounds;
in float cornerRadius;
uniform sampler2D glyphTexture;
out vec4 outputColor;
void main() {
  if (cornerRadius < 0.0) {
    outputColor = vec4(fillColor.rgb, fillColor.a * texture(glyphTexture, textureUV).r);
    return;
  }
  vec2 center = rectBounds.xy + rectBounds.zw * 0.5;
  float radius = min(cornerRadius, min(rectBounds.z, rectBounds.w) * 0.5);
  vec2 q = abs(localPosition - center) - (rectBounds.zw * 0.5 - vec2(radius));
  float distance = length(max(q, vec2(0.0))) + min(max(q.x, q.y), 0.0) - radius;
  float alpha = 1.0 - smoothstep(-0.5, 0.5, distance);
  outputColor = vec4(fillColor.rgb, fillColor.a * alpha);
}
`
