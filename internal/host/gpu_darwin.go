//go:build darwin

package host

import (
	"fmt"
	"image"
	"math"
	"structs"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/r1cardohj/vuedraw/internal/text"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

const (
	mtlPixelFormatR8Unorm             = 10
	mtlPixelFormatRGBA8Unorm          = 70
	mtlPixelFormatBGRA8Unorm          = 80
	mtlPrimitiveTriangle              = 3
	mtlLoadActionLoad                 = 1
	mtlLoadActionClear                = 2
	mtlStoreActionStore               = 1
	mtlBlendFactorSourceAlpha         = 4
	mtlBlendFactorOneMinusSourceAlpha = 5
	mtlBlendZero                      = 0
	mtlBlendOne                       = 1
	mtlResourceUsageShaderRead        = 1
)

type mtlOrigin struct {
	_ structs.HostLayout
	X uint
	Y uint
	Z uint
}

type mtlSize struct {
	_      structs.HostLayout
	Width  uint
	Height uint
	Depth  uint
}

type mtlRegion struct {
	_      structs.HostLayout
	Origin mtlOrigin
	Size   mtlSize
}

type mtlScissorRect struct {
	_      structs.HostLayout
	X      uint
	Y      uint
	Width  uint
	Height uint
}

type mtlClearColor struct {
	_     structs.HostLayout
	Red   float64
	Green float64
	Blue  float64
	Alpha float64
}

type metalViewport struct {
	_                structs.HostLayout
	Width            float32
	Height           float32
	Contrast         float32
	GammaX           float32
	GammaY           float32
	GammaZ           float32
	GammaW           float32
	SubpixelContrast float32
}

type gpuContext struct {
	layer               objc.ID
	device              objc.ID
	queue               objc.ID
	library             objc.ID
	pipeline            objc.ID
	dummyTexture        objc.ID
	glyphs              *glyphCache
	renderer            *renderer
	textures            map[uint32]objc.ID
	imageTextures       map[string]uint32
	nextTexture         uint32
	scale               float64
	presenter           *metalPresenter
	awaitingDrawable    atomic.Bool
	canvasLibrary       objc.ID
	canvasEvent         objc.ID
	canvasDrawn         bool
	canvasSignal        uint64
	canvasPipeline      objc.ID
	canvasErasePipeline objc.ID
	canvasVersions      map[string]int
	canvasSizes         map[string][2]int
}

func newGPUContext(layer objc.ID, renderer *renderer, scale float64, wake func()) (*gpuContext, error) {
	metal, err := metalFramework()
	if err != nil {
		return nil, err
	}
	if _, err := purego.Dlopen(
		"/System/Library/Frameworks/QuartzCore.framework/QuartzCore",
		purego.RTLD_GLOBAL|purego.RTLD_NOW,
	); err != nil {
		return nil, fmt.Errorf("load QuartzCore framework: %w", err)
	}
	var createDevice func() objc.ID
	purego.RegisterLibFunc(&createDevice, metal, "MTLCreateSystemDefaultDevice")
	device := createDevice()
	if device == 0 {
		return nil, fmt.Errorf("MTLCreateSystemDefaultDevice returned no device")
	}
	queue := device.Send(selector("newCommandQueue"))
	if queue == 0 {
		device.Send(selector("release"))
		return nil, fmt.Errorf("create Metal command queue")
	}
	layer.Send(selector("setDevice:"), device)
	layer.Send(selector("setPixelFormat:"), uint(mtlPixelFormatBGRA8Unorm))
	layer.Send(selector("setFramebufferOnly:"), true)

	var compileError objc.ID
	library := device.Send(
		selector("newLibraryWithSource:options:error:"), nsString(metalShaderSource), objc.ID(0), &compileError,
	)
	if library == 0 {
		queue.Send(selector("release"))
		device.Send(selector("release"))
		return nil, fmt.Errorf("compile Metal shaders: %s", nsErrorString(compileError))
	}
	vertexFunction := library.Send(selector("newFunctionWithName:"), nsString("vuedrawVertex"))
	fragmentFunction := library.Send(selector("newFunctionWithName:"), nsString("vuedrawFragment"))
	if vertexFunction == 0 || fragmentFunction == 0 {
		library.Send(selector("release"))
		queue.Send(selector("release"))
		device.Send(selector("release"))
		return nil, fmt.Errorf("load Metal shader functions")
	}
	descriptor := objc.ID(objc.GetClass("MTLRenderPipelineDescriptor")).Send(selector("new"))
	descriptor.Send(selector("setVertexFunction:"), vertexFunction)
	descriptor.Send(selector("setFragmentFunction:"), fragmentFunction)
	attachment := descriptor.Send(selector("colorAttachments")).Send(selector("objectAtIndexedSubscript:"), uint(0))
	attachment.Send(selector("setPixelFormat:"), uint(mtlPixelFormatBGRA8Unorm))
	attachment.Send(selector("setBlendingEnabled:"), true)
	attachment.Send(selector("setSourceRGBBlendFactor:"), uint(mtlBlendFactorSourceAlpha))
	attachment.Send(selector("setDestinationRGBBlendFactor:"), uint(mtlBlendFactorOneMinusSourceAlpha))
	attachment.Send(selector("setSourceAlphaBlendFactor:"), uint(mtlBlendFactorSourceAlpha))
	attachment.Send(selector("setDestinationAlphaBlendFactor:"), uint(mtlBlendFactorOneMinusSourceAlpha))
	pipeline := device.Send(selector("newRenderPipelineStateWithDescriptor:error:"), descriptor, &compileError)
	descriptor.Send(selector("release"))
	vertexFunction.Send(selector("release"))
	fragmentFunction.Send(selector("release"))
	if pipeline == 0 {
		library.Send(selector("release"))
		queue.Send(selector("release"))
		device.Send(selector("release"))
		return nil, fmt.Errorf("create Metal render pipeline: %s", nsErrorString(compileError))
	}
	gpu := &gpuContext{
		layer: layer, device: device, queue: queue, library: library, pipeline: pipeline,
		glyphs: newGlyphCache(), renderer: renderer, textures: make(map[uint32]objc.ID), imageTextures: make(map[string]uint32),
		nextTexture: 1, scale: scale,
		canvasVersions: make(map[string]int), canvasSizes: make(map[string][2]int),
	}
	gpu.dummyTexture = gpu.newTexture(1, 1)
	if gpu.dummyTexture == 0 {
		gpu.close()
		return nil, fmt.Errorf("create Metal fallback texture")
	}
	white := []byte{255}
	gpu.dummyTexture.Send(
		selector("replaceRegion:mipmapLevel:withBytes:bytesPerRow:"),
		mtlRegion{Size: mtlSize{Width: 1, Height: 1, Depth: 1}}, uint(0), unsafe.Pointer(&white[0]), uint(1),
	)
	gpu.canvasEvent = device.Send(selector("newSharedEvent"))
	if err := gpu.canvasPipelines(); err != nil {
		// Canvas commands then rasterize on the CPU, which the renderer
		// picks up because renderer.canvasGPU stays false.
		renderer.canvasGPU = false
	}
	gpu.presenter = newMetalPresenter(layer, wake, &gpu.awaitingDrawable)
	gpu.presenter.start()
	return gpu, nil
}

func (gpu *gpuContext) newTexture(width, height int) objc.ID {
	return gpu.newTextureFormat(width, height, mtlPixelFormatR8Unorm)
}

func (gpu *gpuContext) newTextureFormat(width, height int, format uint) objc.ID {
	descriptor := objc.ID(objc.GetClass("MTLTextureDescriptor")).Send(
		selector("texture2DDescriptorWithPixelFormat:width:height:mipmapped:"),
		format, uint(width), uint(height), false,
	)
	descriptor.Send(selector("setUsage:"), uint(mtlResourceUsageShaderRead))
	return gpu.device.Send(selector("newTextureWithDescriptor:"), descriptor)
}

func (gpu *gpuContext) texture(id uint32) objc.ID {
	if id == 0 {
		return gpu.dummyTexture
	}
	if texture := gpu.textures[id]; texture != 0 {
		return texture
	}
	return gpu.dummyTexture
}

func (gpu *gpuContext) render(frame renderFrame) error {
	width := max(1, int(math.Ceil(frame.Viewport.Width)))
	height := max(1, int(math.Ceil(frame.Viewport.Height)))
	if gpu.renderer.native != nil {
		gpu.renderer.native.BeginFrame()
	}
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
	// Canvas passes run first: the main pass below samples the textures
	// they write, in a command buffer the queue orders after theirs.
	var canvasBuffers []objc.ID
	canvasSignal := uint64(0)
	if gpu.canvasEnabled() {
		if canvasBuffer := gpu.queue.Send(selector("commandBuffer")); canvasBuffer != 0 {
			canvasBuffers = gpu.renderCanvases(canvasBuffer, frame.Commands)
			if gpu.canvasDrawn {
				gpu.canvasSignal++
				canvasSignal = gpu.canvasSignal
				canvasBuffer.Send(selector("encodeSignalEvent:value:"), gpu.canvasEvent, canvasSignal)
				canvasBuffer.Send(selector("commit"))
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
						X: penX + entry.offsetX, Y: command.Y + entry.offsetY,
						Width: float64(entry.region.w) / gpu.scale, Height: float64(entry.region.h) / gpu.scale, Color: command.Color,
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

	if gpu.renderer.native != nil && gpu.renderer.native.Full() {
		gpu.renderer.native.MakeRoom()
		if gpu.renderer.repaint != nil {
			gpu.renderer.repaint()
		}
	}
	drawable := gpu.presenter.take()
	if drawable == 0 {
		gpu.awaitingDrawable.Store(true)
		gpu.presenter.start()
		return nil
	}
	gpu.awaitingDrawable.Store(false)
	defer drawable.Send(selector("release"))
	pass := objc.ID(objc.GetClass("MTLRenderPassDescriptor")).Send(selector("renderPassDescriptor"))
	attachment := pass.Send(selector("colorAttachments")).Send(selector("objectAtIndexedSubscript:"), uint(0))
	attachment.Send(selector("setTexture:"), drawable.Send(selector("texture")))
	attachment.Send(selector("setLoadAction:"), uint(mtlLoadActionClear))
	attachment.Send(selector("setStoreAction:"), uint(mtlStoreActionStore))
	attachment.Send(selector("setClearColor:"), mtlClearColor{Red: 243.0 / 255, Green: 244.0 / 255, Blue: 246.0 / 255, Alpha: 1})
	commandBuffer := gpu.queue.Send(selector("commandBuffer"))
	if commandBuffer == 0 {
		return fmt.Errorf("create Metal command buffer")
	}
	if canvasSignal > 0 {
		commandBuffer.Send(selector("encodeWaitForEvent:value:"), gpu.canvasEvent, canvasSignal)
	}
	encoder := commandBuffer.Send(selector("renderCommandEncoderWithDescriptor:"), pass)
	if encoder == 0 {
		return fmt.Errorf("create Metal render encoder")
	}
	encoder.Send(selector("setRenderPipelineState:"), gpu.pipeline)
	viewport := metalViewport{Width: float32(width), Height: float32(height)}
	if gpu.renderer.native != nil {
		tp := gpu.renderer.native.TextParams()
		viewport.Contrast = tp.Contrast
		viewport.GammaX, viewport.GammaY, viewport.GammaZ, viewport.GammaW = tp.GammaRatios[0], tp.GammaRatios[1], tp.GammaRatios[2], tp.GammaRatios[3]
		viewport.SubpixelContrast = tp.SubpixelContrast
	}
	encoder.Send(
		selector("setVertexBytes:length:atIndex:"), unsafe.Pointer(&viewport), uint(unsafe.Sizeof(viewport)), uint(1),
	)
	encoder.Send(
		selector("setFragmentBytes:length:atIndex:"), unsafe.Pointer(&viewport), uint(unsafe.Sizeof(viewport)), uint(1),
	)
	var vertexBuffer objc.ID
	if len(vertices) > 0 {
		vertexBuffer = gpu.device.Send(
			selector("newBufferWithBytes:length:options:"), unsafe.Pointer(&vertices[0]),
			uint(len(vertices)*int(unsafe.Sizeof(gpuVertex{}))), uint(0),
		)
		if vertexBuffer == 0 {
			encoder.Send(selector("endEncoding"))
			return fmt.Errorf("create Metal vertex buffer")
		}
		encoder.Send(selector("setVertexBuffer:offset:atIndex:"), vertexBuffer, uint(0), uint(0))
		drawableSize := objc.Send[nsSize](gpu.layer, selector("drawableSize"))
		for _, draw := range ranges {
			encoder.Send(selector("setFragmentTexture:atIndex:"), gpu.texture(draw.texture), uint(0))
			encoder.Send(selector("setScissorRect:"), metalScissor(draw.clip, drawableSize, gpu.scale))
			encoder.Send(
				selector("drawPrimitives:vertexStart:vertexCount:"),
				uint(mtlPrimitiveTriangle), uint(draw.first), uint(draw.count),
			)
		}
	}
	encoder.Send(selector("endEncoding"))
	commandBuffer.Send(selector("presentDrawable:"), drawable)
	commandBuffer.Send(selector("commit"))
	if vertexBuffer != 0 {
		vertexBuffer.Send(selector("release"))
	}
	for _, buffer := range canvasBuffers {
		buffer.Send(selector("release"))
	}
	gpu.presenter.start()
	return nil
}

func metalScissor(clip *clipRect, drawable nsSize, scale float64) mtlScissorRect {
	width := max(0.0, drawable.Width)
	height := max(0.0, drawable.Height)
	if scale <= 0 {
		scale = 1
	}
	if clip == nil {
		return mtlScissorRect{Width: uint(width), Height: uint(height)}
	}
	x0 := min(width, max(0.0, math.Floor(clip.X*scale)))
	y0 := min(height, max(0.0, math.Floor(clip.Y*scale)))
	x1 := min(width, max(x0, math.Ceil((clip.X+clip.Width)*scale)))
	y1 := min(height, max(y0, math.Ceil((clip.Y+clip.Height)*scale)))
	return mtlScissorRect{X: uint(x0), Y: uint(y0), Width: uint(x1 - x0), Height: uint(y1 - y0)}
}

func (gpu *gpuContext) glyphKeyFor(command renderCommand, char rune) glyphKey {
	return glyphKey{
		char: char,
		size: int(math.Round(command.FontSize * 64 * gpu.scale)),
		face: gpu.renderer.faceForRune(char, command.FontSize*gpu.scale, command.FontWeight),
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
		Dst: bitmap, Src: image.White, Face: face,
		Dot: fixed.Point26_6{X: glyphPad * 64, Y: fixed.Int26_6((ascent + glyphPad) * 64)},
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
		texture := gpu.newTexture(atlasSize, atlasSize)
		if texture == 0 {
			return false
		}
		page.texture = gpu.nextTexture
		gpu.nextTexture++
		gpu.textures[page.texture] = texture
	}
	gpu.textures[page.texture].Send(
		selector("replaceRegion:mipmapLevel:withBytes:bytesPerRow:"),
		mtlRegion{
			Origin: mtlOrigin{X: uint(region.x), Y: uint(region.y)},
			Size:   mtlSize{Width: uint(region.w), Height: uint(region.h), Depth: 1},
		},
		uint(0), unsafe.Pointer(&alpha[0]), uint(region.w),
	)
	entry := &glyphEntry{
		page: page, region: region, advance: float64(advance) / 64 / gpu.scale,
		offsetX: -glyphPad / gpu.scale, offsetY: float64(-(ascent + glyphPad)) / gpu.scale, empty: empty,
	}
	gpu.glyphs.entries[key] = entry
	gpu.glyphs.bytes += width * height
	gpu.glyphs.touch(entry)
	for gpu.glyphs.bytes > glyphBudget {
		victim := gpu.glyphs.evictLRU()
		if victim == nil {
			break
		}
		if texture := gpu.textures[victim.texture]; texture != 0 {
			texture.Send(selector("release"))
			delete(gpu.textures, victim.texture)
		}
	}
	return true
}

func (gpu *gpuContext) close() {
	gpu.awaitingDrawable.Store(false)
	if gpu.presenter != nil {
		gpu.presenter.close()
		gpu.presenter = nil
	}
	for id, texture := range gpu.textures {
		texture.Send(selector("release"))
		delete(gpu.textures, id)
	}
	for _, object := range []*objc.ID{&gpu.dummyTexture, &gpu.pipeline, &gpu.library, &gpu.queue, &gpu.device} {
		if *object != 0 {
			(*object).Send(selector("release"))
			*object = 0
		}
	}
}

const metalShaderSource = `
#include <metal_stdlib>
using namespace metal;

typedef struct {
  packed_float2 position;
  packed_float2 uv;
  packed_float4 color;
  packed_float4 rect;
  float radius;
  packed_float4 radii;
  packed_float4 border;
  packed_float4 borderWidths;
  packed_float4 shadow;
} GPUVertex;

typedef struct {
  float width;
  float height;
  float contrast;
  float gammaX;
  float gammaY;
  float gammaZ;
  float gammaW;
  float subpixelContrast;
} Viewport;

struct VertexOutput {
  float4 position [[position]];
  float2 localPosition;
  float2 textureUV;
  float4 fillColor;
  float4 rectBounds;
  float cornerRadius;
  float4 cornerRadii;
  float4 borderInfo;
  float4 borderWidthsInfo;
  float4 shadowInfo;
};

vertex VertexOutput vuedrawVertex(
  uint vertexID [[vertex_id]],
  const device GPUVertex *vertices [[buffer(0)]],
  constant Viewport &viewport [[buffer(1)]]
) {
  const device GPUVertex &value = vertices[vertexID];
  float2 normalized = float2(value.position) / float2(viewport.width, viewport.height);
  VertexOutput output;
  output.position = float4(normalized.x * 2.0 - 1.0, 1.0 - normalized.y * 2.0, 0.0, 1.0);
  output.localPosition = float2(value.position);
  output.textureUV = float2(value.uv);
  output.fillColor = float4(value.color);
  output.rectBounds = float4(value.rect);
  output.cornerRadius = value.radius;
  output.cornerRadii = float4(value.radii);
  output.borderInfo = float4(value.border);
  output.borderWidthsInfo = float4(value.borderWidths);
  output.shadowInfo = float4(value.shadow);
  return output;
}

float textCoverage(float a, float3 c, float contrast, float boost, float4 g) {
  float k = contrast * clamp(3.0 - 4.0 * dot(c, float3(0.30, 0.59, 0.11)), 0.0, 1.0) + boost;
  a = a * (k + 1.0) / (a * k + 1.0);
  float f = dot(c, float3(0.25, 0.5, 0.25));
  return clamp(a + a * (1.0 - a) * ((g.x * f + g.y) * a + (g.z * f + g.w)), 0.0, 1.0);
}

float3 subpixelCoverage(float3 a, float3 c, float contrast, float boost, float4 g) {
  float k = contrast * clamp(3.0 - 4.0 * dot(c, float3(0.30, 0.59, 0.11)), 0.0, 1.0) + boost;
  float3 v = a * (k + 1.0) / (a * k + 1.0);
  return clamp(v + v * (1.0 - v) * ((g.x * c + g.y) * v + (g.z * c + g.w)), 0.0, 1.0);
}

float roundedBoxDistance(float2 d, float2 halfSize, float4 radii) {
  float radius = d.x < 0.0 ? (d.y < 0.0 ? radii.x : radii.z) : (d.y < 0.0 ? radii.y : radii.w);
  radius = max(0.0, min(radius, min(halfSize.x, halfSize.y)));
  float2 q = abs(d) - (halfSize - float2(radius));
  return length(max(q, float2(0.0))) + min(max(q.x, q.y), 0.0) - radius;
}

fragment float4 vuedrawFragment(
  VertexOutput input [[stage_in]],
  texture2d<float> glyphTexture [[texture(0)]],
  constant Viewport &viewport [[buffer(1)]]
) {
  if (input.cornerRadius < -3.5) {
    float blur = max(input.shadowInfo.z, 0.001);
    float spread = input.shadowInfo.w;
    float2 halfSize = input.rectBounds.zw * 0.5 + float2(spread);
    float2 d = input.localPosition - (input.rectBounds.xy + input.rectBounds.zw * 0.5 + input.shadowInfo.xy);
    float distance = roundedBoxDistance(d, halfSize, input.cornerRadii + float4(spread));
    float alpha = 1.0 - smoothstep(-blur * 0.5, blur * 0.5, distance);
    float2 d0 = input.localPosition - (input.rectBounds.xy + input.rectBounds.zw * 0.5);
    float distance0 = roundedBoxDistance(d0, input.rectBounds.zw * 0.5, input.cornerRadii);
    alpha *= smoothstep(-0.5, 0.5, distance0);
    return float4(input.fillColor.rgb, input.fillColor.a * alpha);
  }
  if (input.cornerRadius < 0.0) {
    constexpr sampler glyphSampler(filter::linear, address::clamp_to_edge);
    float4 texel = glyphTexture.sample(glyphSampler, input.textureUV);
    if (input.cornerRadius < -2.5) {
      float3 cov = subpixelCoverage(texel.rgb, input.fillColor.rgb, viewport.subpixelContrast, input.rectBounds.w, float4(viewport.gammaX, viewport.gammaY, viewport.gammaZ, viewport.gammaW));
      return float4(mix(input.rectBounds.rgb, input.fillColor.rgb, cov), 1.0);
    }
    if (input.cornerRadius < -1.5) {
      return float4(texel.rgb / max(texel.a, 0.004), texel.a * input.fillColor.a);
    }
    float cov = textCoverage(texel.r, input.fillColor.rgb, viewport.contrast, input.rectBounds.w, float4(viewport.gammaX, viewport.gammaY, viewport.gammaZ, viewport.gammaW));
    return float4(input.fillColor.rgb, input.fillColor.a * cov);
  }
  float2 center = input.rectBounds.xy + input.rectBounds.zw * 0.5;
  float2 d = input.localPosition - center;
  float radius = d.x < 0.0 ? (d.y < 0.0 ? input.cornerRadii.x : input.cornerRadii.z) : (d.y < 0.0 ? input.cornerRadii.y : input.cornerRadii.w);
  radius = min(radius, min(input.rectBounds.z, input.rectBounds.w) * 0.5);
  float2 q = abs(d) - (input.rectBounds.zw * 0.5 - float2(radius));
  float distance = length(max(q, float2(0.0))) + min(max(q.x, q.y), 0.0) - radius;
  float alpha = 1.0 - smoothstep(-0.5, 0.5, distance);
  float4 bw = input.borderWidthsInfo;
  if (bw.x + bw.y + bw.z + bw.w > 0.0) {
    float innerRadius = d.x < 0.0 ? (d.y < 0.0 ? max(0.0, radius - max(bw.x, bw.w)) : max(0.0, radius - max(bw.z, bw.w))) : (d.y < 0.0 ? max(0.0, radius - max(bw.x, bw.y)) : max(0.0, radius - max(bw.z, bw.y)));
    float2 di = d - float2((bw.w - bw.y) * 0.5, (bw.x - bw.z) * 0.5);
    float2 halfInner = input.rectBounds.zw * 0.5 - float2((bw.w + bw.y) * 0.5, (bw.x + bw.z) * 0.5);
    float2 qi = abs(di) - (halfInner - float2(innerRadius));
    float distanceInner = length(max(qi, float2(0.0))) + min(max(qi.x, qi.y), 0.0) - innerRadius;
    float inner = 1.0 - smoothstep(-0.5, 0.5, distanceInner);
    float ring = max(alpha - inner, 0.0) * input.borderInfo.w;
    float outAlpha = ring + input.fillColor.a * inner;
    float3 col = input.borderInfo.rgb * ring + input.fillColor.rgb * input.fillColor.a * inner;
    return float4(col / max(outAlpha, 0.004), outAlpha);
  }
  return float4(input.fillColor.rgb, input.fillColor.a * alpha);
}
`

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
	pix := imagePixels(img, b, false)
	texture := gpu.newTextureFormat(w, h, mtlPixelFormatRGBA8Unorm)
	if texture == 0 {
		return 0
	}
	id := gpu.nextTexture
	gpu.nextTexture++
	gpu.textures[id] = texture
	gpu.imageTextures[src] = id
	texture.Send(
		selector("replaceRegion:mipmapLevel:withBytes:bytesPerRow:"),
		mtlRegion{Size: mtlSize{Width: uint(w), Height: uint(h), Depth: 1}},
		uint(0), unsafe.Pointer(&pix[0]), uint(w*4),
	)
	return id
}

func (gpu *gpuContext) evictImage(src string) {
	id, ok := gpu.imageTextures[src]
	if !ok {
		return
	}
	if texture, ok := gpu.textures[id]; ok {
		texture.Send(selector("release"))
		delete(gpu.textures, id)
	}
	delete(gpu.imageTextures, src)
	delete(gpu.canvasVersions, src)
	delete(gpu.canvasSizes, src)
}

func (gpu *gpuContext) refreshImage(src string, region image.Rectangle) {
	id, ok := gpu.imageTextures[src]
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
	pix := imagePixels(img, rect, false)
	gpu.textures[id].Send(
		selector("replaceRegion:mipmapLevel:withBytes:bytesPerRow:"),
		mtlRegion{
			Origin: mtlOrigin{X: uint(rect.Min.X), Y: uint(rect.Min.Y)},
			Size:   mtlSize{Width: uint(w), Height: uint(h), Depth: 1},
		},
		uint(0), unsafe.Pointer(&pix[0]), uint(w*4),
	)
}

func (gpu *gpuContext) ensureNativeGlyph(command renderCommand, g text.Glyph, gi text.GlyphImage, subX int, shade text.Shade) *glyphEntry {
	key := nativeGlyphKey(command, g, gpu.scale, subX, shade)
	if entry, ok := gpu.glyphs.entries[key]; ok && !(entry.empty && gi.OK) {
		gpu.glyphs.touch(entry)
		return entry
	}
	pix, colored, subpixel := nativeGlyphPixels(gpu.renderer, gi)
	if len(pix) == 0 {
		entry := &glyphEntry{empty: true, advance: float64(g.Advance) / gpu.scale}
		gpu.glyphs.entries[key] = entry
		return entry
	}
	w, h := int(gi.W), int(gi.H)
	var page *atlasPage
	var region atlasRegion
	if colored {
		page = &atlasPage{color: true, penX: atlasSize, shelfY: atlasSize}
		region = atlasRegion{x: 0, y: 0, w: w, h: h}
		texture := gpu.newTextureFormat(w, h, mtlPixelFormatRGBA8Unorm)
		if texture == 0 {
			return nil
		}
		page.texture = gpu.nextTexture
		gpu.nextTexture++
		gpu.textures[page.texture] = texture
		texture.Send(
			selector("replaceRegion:mipmapLevel:withBytes:bytesPerRow:"),
			mtlRegion{Size: mtlSize{Width: uint(w), Height: uint(h), Depth: 1}},
			uint(0), unsafe.Pointer(&pix[0]), uint(w*4),
		)
		gpu.glyphs.pages = append(gpu.glyphs.pages, page)
	} else {
		var ok bool
		page, region, ok = gpu.glyphs.place(w, h, false)
		if !ok {
			return nil
		}
		if page.texture == 0 {
			texture := gpu.newTexture(atlasSize, atlasSize)
			if texture == 0 {
				return nil
			}
			page.texture = gpu.nextTexture
			gpu.nextTexture++
			gpu.textures[page.texture] = texture
		}
		gpu.textures[page.texture].Send(
			selector("replaceRegion:mipmapLevel:withBytes:bytesPerRow:"),
			mtlRegion{
				Origin: mtlOrigin{X: uint(region.x), Y: uint(region.y)},
				Size:   mtlSize{Width: uint(region.w), Height: uint(region.h), Depth: 1},
			},
			uint(0), unsafe.Pointer(&pix[0]), uint(region.w),
		)
	}
	entry := &glyphEntry{
		page:     page,
		region:   region,
		advance:  float64(g.Advance) / gpu.scale,
		offsetX:  float64(gi.Left) / gpu.scale,
		offsetY:  float64(gi.Top) / gpu.scale,
		colored:  colored,
		subpixel: subpixel,
		thin:     gi.Thin,
	}
	gpu.glyphs.entries[key] = entry
	gpu.glyphs.bytes += len(pix)
	gpu.glyphs.touch(entry)
	for gpu.glyphs.bytes > glyphBudget {
		victim := gpu.glyphs.evictLRU()
		if victim == nil {
			break
		}
		if texture := gpu.textures[victim.texture]; texture != 0 {
			texture.Send(selector("release"))
			delete(gpu.textures, victim.texture)
		}
	}
	return entry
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
		baseline := float64(r.native.Baseline(float32((offsetY + float64(line.Baseline)) * gpu.scale)))
		for _, g := range line.Glyphs {
			if g.Object {
				continue
			}
			pen := (command.X + float64(g.X)) * gpu.scale
			gcolor := command.Color
			if s := spanColor(spans, g); s != "" {
				gcolor = s
			}
			clr := parseColor(gcolor)
			shade := text.ShadeOf(clr.R, clr.G, clr.B)
			gi := r.native.Glyph(g.Font, g.ID, float32(gpu.scale), float32(pen), shade, command.Opaque, true)
			entry := gpu.ensureNativeGlyph(command, g, gi, nativeGlyphPhase(r, g.Font, float32(gpu.scale), float32(pen), command.Opaque), shade)
			if entry == nil || entry.empty {
				continue
			}
			gpu.glyphs.touch(entry)
			quad := renderCommand{
				X:      math.Floor(pen)/gpu.scale + float64(gi.Left)/gpu.scale,
				Y:      baseline/gpu.scale + entry.offsetY,
				Width:  float64(entry.region.w) / gpu.scale,
				Height: float64(entry.region.h) / gpu.scale,
				Color:  gcolor,
			}
			radius := -1.0
			u0, v0, u1, v1 := 0.0, 0.0, 1.0, 1.0
			if entry.subpixel {
				radius = -3.0
			} else if entry.colored {
				radius = -2.0
			} else {
				u0 = float64(entry.region.x) / atlasSize
				v0 = float64(entry.region.y) / atlasSize
				u1 = float64(entry.region.x+entry.region.w) / atlasSize
				v1 = float64(entry.region.y+entry.region.h) / atlasSize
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
		for _, u := range r.underlineStrokes(command, layout, li, js, offsetY, float32(gpu.scale)) {
			quad := renderCommand{
				X: float64(u.stroke.X0) / gpu.scale, Y: float64(u.stroke.Top) / gpu.scale,
				Width: float64(u.stroke.X1-u.stroke.X0) / gpu.scale, Height: float64(u.stroke.Bottom-u.stroke.Top) / gpu.scale,
				Color: u.color,
			}
			vertices = append(vertices, quadVertices(quad, 0, 0, 1, 1, 0)...)
			ranges = appendDrawRange(ranges, int32(len(vertices)-6), 0, command.Clip)
		}
	}
	return vertices, ranges
}
