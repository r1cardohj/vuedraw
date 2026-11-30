//go:build windows

package main

import (
	"fmt"
	"image"
	"math"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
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
	glFinish                   func()
	glScissor                  func(int32, int32, int32, int32)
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

type textTextureKey struct {
	Text     string
	FontSize float64
	Weight   string
}

type gpuTexture struct {
	ID     uint32
	Width  int
	Height int
	Ascent int
}

type gpuContext struct {
	dc              uintptr
	context         uintptr
	program         uint32
	vao             uint32
	vbo             uint32
	viewportUniform int32
	textures        map[textTextureKey]gpuTexture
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
		{&glFinish, "glFinish"},
		{&glScissor, "glScissor"},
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
		textures: make(map[textTextureKey]gpuTexture),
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

	type drawRange struct {
		first   int32
		count   int32
		texture uint32
		clip    *clipRect
	}
	vertices := make([]gpuVertex, 0, len(frame.Commands)*6)
	ranges := make([]drawRange, 0, len(frame.Commands))
	for _, command := range frame.Commands {
		first := int32(len(vertices))
		switch command.Kind {
		case "rect":
			vertices = append(vertices, quadVertices(command, 0, 0, 1, 1, command.Radius)...)
			ranges = append(ranges, drawRange{first: first, count: 6, clip: command.Clip})
		case "text":
			texture := gpu.textTexture(command)
			if texture.ID == 0 {
				continue
			}
			command.Y -= float64(texture.Ascent)
			command.Width = float64(texture.Width)
			command.Height = float64(texture.Height)
			vertices = append(vertices, quadVertices(command, 0, 0, 1, 1, -1)...)
			ranges = append(ranges, drawRange{first: first, count: 6, texture: texture.ID, clip: command.Clip})
		}
	}
	if len(vertices) > 0 {
		glBufferData(
			glArrayBuffer,
			uintptr(len(vertices)*int(unsafe.Sizeof(gpuVertex{}))),
			uintptr(unsafe.Pointer(&vertices[0])),
			glDynamicDraw,
		)
		// drivers may read the source pointer after glBufferData returns; the arena must stay unmodified until then
		glFinish()
		for _, r := range ranges {
			if r.texture != 0 {
				glBindTexture(glTexture2D, r.texture)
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

func (gpu *gpuContext) textTexture(command renderCommand) gpuTexture {
	key := textTextureKey{
		Text:     command.Text,
		FontSize: command.FontSize,
		Weight:   fmt.Sprint(command.FontWeight),
	}
	if texture, ok := gpu.textures[key]; ok {
		return texture
	}
	runs := gpu.renderer.textRuns(command.Text, command.FontSize, command.FontWeight)
	runWidth, runAscent, runDescent := measureRuns(runs)
	ascent := runAscent.Ceil()
	height := (runAscent + runDescent).Ceil()
	width := runWidth.Ceil()
	if width <= 0 || height <= 0 {
		return gpuTexture{}
	}
	bitmap := image.NewRGBA(image.Rect(0, 0, width, height))
	drawRuns(bitmap, image.White, runs, fixed.Point26_6{Y: fixed.Int26_6(ascent * 64)})
	alpha := make([]byte, width*height)
	for index := range alpha {
		alpha[index] = bitmap.Pix[index*4+3]
	}

	texture := gpuTexture{Width: width, Height: height, Ascent: ascent}
	glGenTextures(1, &texture.ID)
	glBindTexture(glTexture2D, texture.ID)
	glTexParameteri(glTexture2D, glTextureMinFilter, glLinear)
	glTexParameteri(glTexture2D, glTextureMagFilter, glLinear)
	glTexParameteri(glTexture2D, glTextureWrapS, glClampToEdge)
	glTexParameteri(glTexture2D, glTextureWrapT, glClampToEdge)
	glPixelStorei(glUnpackAlignment, 1)
	glTexImage2D(
		glTexture2D,
		0,
		glR8,
		int32(width),
		int32(height),
		0,
		glRed,
		glUnsignedByte,
		uintptr(unsafe.Pointer(&alpha[0])),
	)
	// drivers may read the source pointer after glTexImage2D returns; alpha must stay unmodified until then
	glFinish()
	gpu.textures[key] = texture
	return texture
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
