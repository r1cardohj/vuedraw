package host

import (
	"encoding/json"
	"fmt"
	"math"
	"unsafe"

	"github.com/ebitengine/purego/objc"
)

const mtlResourceUsageRenderTarget = 4

const canvasMetalShaderSource = `
#include <metal_stdlib>
using namespace metal;
struct CanvasUniforms {
	float2 size;
	float4 color;
	float count;
	float mode;
	float halfWidth;
	float evenOdd;
};
vertex float4 canvasVertex(uint vid [[vertex_id]],
                           constant float2* pts [[buffer(0)]],
                           constant CanvasUniforms& u [[buffer(1)]]) {
	float2 p = pts[vid];
	return float4(p.x / u.size.x * 2.0 - 1.0, 1.0 - p.y / u.size.y * 2.0, 0.0, 1.0);
}
static float canvasSegDist(float2 p, float4 e) {
	float2 pa = p - e.xy, ba = e.zw - e.xy;
	float bb = dot(ba, ba);
	float h = bb < 1e-12 ? 0.0 : clamp(dot(pa, ba) / bb, 0.0, 1.0);
	return length(pa - ba * h);
}
fragment float4 canvasFragment(float4 pos [[position]],
                               constant CanvasUniforms& u [[buffer(1)]],
                               constant float4* edges [[buffer(0)]]) {
	float2 p = pos.xy;
	int n = int(u.count);
	float d = 1e9;
	float wind = 0.0;
	for (int i = 0; i < n; i++) {
		float4 e = edges[i];
		d = min(d, canvasSegDist(p, e));
		if ((e.y <= p.y && e.w > p.y) || (e.w <= p.y && e.y > p.y)) {
			float x = e.x + (p.y - e.y) / (e.w - e.y) * (e.z - e.x);
			if (x > p.x) wind += e.w > e.y ? 1.0 : -1.0;
		}
	}
	float cov;
	if (u.mode > 0.5 && u.mode < 1.5) {
		cov = clamp(u.halfWidth + 0.5 - d, 0.0, 1.0);
	} else {
		bool inside = u.evenOdd > 0.5 ? (int(abs(wind)) % 2 == 1) : (wind != 0.0);
		cov = inside ? clamp(0.5 + d, 0.0, 1.0) : clamp(0.5 - d, 0.0, 1.0);
	}
	if (u.mode > 1.5) return float4(0.0, 0.0, 0.0, cov);
	float a = u.color.a * cov;
	return float4(u.color.rgb * a, a);
}
`

type canvasMetalUniforms struct {
	Size      [2]float32
	_         [2]float32
	Color     [4]float32
	Count     float32
	Mode      float32
	HalfWidth float32
	EvenOdd   float32
}

func init() {
	if unsafe.Sizeof(canvasMetalUniforms{}) != 48 {
		panic("canvasMetalUniforms must match the MSL CanvasUniforms layout")
	}
}

func (gpu *gpuContext) canvasPipelines() error {
	if gpu.canvasPipeline != 0 {
		return nil
	}
	var compileError objc.ID
	library := gpu.device.Send(
		selector("newLibraryWithSource:options:error:"), nsString(canvasMetalShaderSource), objc.ID(0), &compileError,
	)
	if library == 0 {
		return fmt.Errorf("compile Metal canvas shaders: %s", nsErrorString(compileError))
	}
	gpu.canvasLibrary = library
	vertex := library.Send(selector("newFunctionWithName:"), nsString("canvasVertex"))
	fragment := library.Send(selector("newFunctionWithName:"), nsString("canvasFragment"))
	defer vertex.Send(selector("release"))
	defer fragment.Send(selector("release"))
	if vertex == 0 || fragment == 0 {
		return fmt.Errorf("load Metal canvas shader functions")
	}
	makePipeline := func(srcRGB, dstRGB, srcA, dstA uint) (objc.ID, error) {
		descriptor := objc.ID(objc.GetClass("MTLRenderPipelineDescriptor")).Send(selector("new"))
		defer descriptor.Send(selector("release"))
		descriptor.Send(selector("setVertexFunction:"), vertex)
		descriptor.Send(selector("setFragmentFunction:"), fragment)
		attachment := descriptor.Send(selector("colorAttachments")).Send(selector("objectAtIndexedSubscript:"), uint(0))
		attachment.Send(selector("setPixelFormat:"), uint(mtlPixelFormatRGBA8Unorm))
		attachment.Send(selector("setBlendingEnabled:"), true)
		attachment.Send(selector("setSourceRGBBlendFactor:"), srcRGB)
		attachment.Send(selector("setDestinationRGBBlendFactor:"), dstRGB)
		attachment.Send(selector("setSourceAlphaBlendFactor:"), srcA)
		attachment.Send(selector("setDestinationAlphaBlendFactor:"), dstA)
		pipeline := gpu.device.Send(selector("newRenderPipelineStateWithDescriptor:error:"), descriptor, &compileError)
		if pipeline == 0 {
			return 0, fmt.Errorf("create Metal canvas pipeline: %s", nsErrorString(compileError))
		}
		return pipeline, nil
	}
	over, err := makePipeline(mtlBlendOne, mtlBlendFactorOneMinusSourceAlpha, mtlBlendOne, mtlBlendFactorOneMinusSourceAlpha)
	if err != nil {
		return err
	}
	erase, err := makePipeline(mtlBlendZero, mtlBlendFactorOneMinusSourceAlpha, mtlBlendZero, mtlBlendFactorOneMinusSourceAlpha)
	if err != nil {
		over.Send(selector("release"))
		return err
	}
	gpu.canvasPipeline = over
	gpu.canvasErasePipeline = erase
	gpu.renderer.canvasGPU = true
	return nil
}

// renderCanvases draws canvas commands into persistent textures before the
// frame's main pass; the main pass then shows them as image quads.
// canvasEnabled reports whether canvas commands can render on the GPU.
func (gpu *gpuContext) canvasEnabled() bool {
	return gpu.renderer.canvasGPU && gpu.canvasEvent != 0
}

func (gpu *gpuContext) renderCanvases(commandBuffer objc.ID, commands []renderCommand) []objc.ID {
	gpu.canvasDrawn = false
	var released []objc.ID
	seen := make(map[string]bool)
	for _, command := range commands {
		if command.Kind != "canvas" {
			continue
		}
		var payload canvasPayload
		if json.Unmarshal([]byte(command.Canvas), &payload) != nil || payload.W <= 0 || payload.H <= 0 {
			continue
		}
		key := fmt.Sprintf("canvas:%d", command.Owner)
		seen[key] = true

		w := max(1, int(math.Ceil(float64(payload.W)*gpu.scale)))
		h := max(1, int(math.Ceil(float64(payload.H)*gpu.scale)))

		if err := gpu.canvasPipelines(); err != nil {
			continue
		}
		texture, _ := gpu.canvasTexture(key, w, h)
		if texture == 0 {
			continue
		}
		pass := objc.ID(objc.GetClass("MTLRenderPassDescriptor")).Send(selector("renderPassDescriptor"))
		attachment := pass.Send(selector("colorAttachments")).Send(selector("objectAtIndexedSubscript:"), uint(0))
		attachment.Send(selector("setTexture:"), texture)
		if payload.Append {
			// Keep what the texture holds and draw the new segments onto it.
			attachment.Send(selector("setLoadAction:"), uint(mtlLoadActionLoad))
		} else {
			attachment.Send(selector("setLoadAction:"), uint(mtlLoadActionClear))
			attachment.Send(selector("setClearColor:"), mtlClearColor{})
		}
		attachment.Send(selector("setStoreAction:"), uint(mtlStoreActionStore))
		encoder := commandBuffer.Send(selector("renderCommandEncoderWithDescriptor:"), pass)
		if encoder == 0 {
			continue
		}
		ops := canvasGPUOps(&payload, gpu.scale)
		var edgeData []float32
		offsets := make([]uint, len(ops))
		for i, op := range ops {
			offsets[i] = uint(len(edgeData) * 4)
			edgeData = append(edgeData, op.edges...)
		}
		var edgeBuffer objc.ID
		if len(edgeData) > 0 {
			edgeBuffer = gpu.device.Send(
				selector("newBufferWithBytes:length:options:"), unsafe.Pointer(&edgeData[0]), uint(len(edgeData)*4), uint(0),
			)
		}
		for i, op := range ops {
			if op.mode == canvasModeClear {
				encoder.Send(selector("setRenderPipelineState:"), gpu.canvasErasePipeline)
			} else {
				encoder.Send(selector("setRenderPipelineState:"), gpu.canvasPipeline)
			}
			uniforms := canvasMetalUniforms{
				Size:      [2]float32{float32(w), float32(h)},
				Color:     op.color,
				Count:     float32(len(op.edges) / 4),
				Mode:      op.mode,
				HalfWidth: op.half,
				EvenOdd:   op.even,
			}
			encoder.Send(selector("setVertexBytes:length:atIndex:"), unsafe.Pointer(&op.quad[0]), uint(48), uint(0))
			encoder.Send(selector("setVertexBytes:length:atIndex:"), unsafe.Pointer(&uniforms), uint(unsafe.Sizeof(uniforms)), uint(1))
			encoder.Send(selector("setFragmentBytes:length:atIndex:"), unsafe.Pointer(&uniforms), uint(unsafe.Sizeof(uniforms)), uint(1))
			if edgeBuffer != 0 {
				encoder.Send(selector("setFragmentBuffer:offset:atIndex:"), edgeBuffer, offsets[i], uint(0))
			}
			encoder.Send(selector("drawPrimitives:vertexStart:vertexCount:"), uint(mtlPrimitiveTriangle), uint(0), uint(6))
		}
		encoder.Send(selector("endEncoding"))
		gpu.canvasDrawn = true
		if edgeBuffer != 0 {
			released = append(released, edgeBuffer)
		}
		gpu.canvasVersions[key] = payload.V
		gpu.canvasSizes[key] = [2]int{w, h}
	}
	for key := range gpu.canvasVersions {
		if !seen[key] {
			gpu.evictImage(key)
		}
	}
	return released
}

func (gpu *gpuContext) canvasTexture(key string, w, h int) (objc.ID, uint32) {
	if id, ok := gpu.imageTextures[key]; ok {
		if texture := gpu.textures[id]; texture != 0 && gpu.canvasSizes[key] == [2]int{w, h} {
			return texture, id
		}
		gpu.evictImage(key)
	}
	descriptor := objc.ID(objc.GetClass("MTLTextureDescriptor")).Send(
		selector("texture2DDescriptorWithPixelFormat:width:height:mipmapped:"),
		uint(mtlPixelFormatRGBA8Unorm), uint(w), uint(h), false,
	)
	descriptor.Send(selector("setUsage:"), uint(mtlResourceUsageShaderRead|mtlResourceUsageRenderTarget))
	texture := gpu.device.Send(selector("newTextureWithDescriptor:"), descriptor)
	if texture == 0 {
		return 0, 0
	}
	id := gpu.nextTexture
	gpu.nextTexture++
	gpu.textures[id] = texture
	gpu.imageTextures[key] = id
	return texture, id
}
