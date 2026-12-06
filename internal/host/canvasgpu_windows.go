package host

import (
	"encoding/json"
	"fmt"
	"math"
	"unsafe"
)

const canvasGLVertexSource = `#version 330 core
layout(location = 0) in vec2 pos;
uniform vec2 uSize;
void main() {
	gl_Position = vec4(pos.x / uSize.x * 2.0 - 1.0, pos.y / uSize.y * 2.0 - 1.0, 0.0, 1.0);
}
`

const canvasGLFragmentSource = `#version 330 core
uniform samplerBuffer uEdges;
uniform int uCount;
uniform vec4 uColor;
uniform float uMode;
uniform float uHalf;
uniform float uEven;
out vec4 frag;
float canvasSegDist(vec2 p, vec4 e) {
	vec2 pa = p - e.xy, ba = e.zw - e.xy;
	float bb = dot(ba, ba);
	float h = bb < 1e-12 ? 0.0 : clamp(dot(pa, ba) / bb, 0.0, 1.0);
	return length(pa - ba * h);
}
void main() {
	vec2 p = gl_FragCoord.xy;
	float d = 1e9;
	float wind = 0.0;
	for (int i = 0; i < uCount; i++) {
		vec4 e = texelFetch(uEdges, i);
		d = min(d, canvasSegDist(p, e));
		if ((e.y <= p.y && e.w > p.y) || (e.w <= p.y && e.y > p.y)) {
			float x = e.x + (p.y - e.y) / (e.w - e.y) * (e.z - e.x);
			if (x > p.x) wind += e.w > e.y ? 1.0 : -1.0;
		}
	}
	float cov;
	if (uMode > 0.5 && uMode < 1.5) {
		cov = clamp(uHalf + 0.5 - d, 0.0, 1.0);
	} else {
		bool inside = uEven > 0.5 ? (int(abs(wind)) % 2 == 1) : (wind != 0.0);
		cov = inside ? clamp(0.5 + d, 0.0, 1.0) : clamp(0.5 - d, 0.0, 1.0);
	}
	if (uMode > 1.5) {
		frag = vec4(0.0, 0.0, 0.0, cov);
		return;
	}
	float a = uColor.a * cov;
	frag = vec4(uColor.rgb * a, a);
}
`

type canvasGLState struct {
	program  uint32
	sizeLoc  int32
	edgesLoc int32
	countLoc int32
	colorLoc int32
	modeLoc  int32
	halfLoc  int32
	evenLoc  int32
	vao      uint32
	vbo      uint32
	edgeBuf  uint32
	edgeTex  uint32
	fbo      uint32
	versions map[string]int
	sizes    map[string][2]int
}

func linkCanvasGLProgram() (uint32, error) {
	vertexShader, err := compileGPUShader(glVertexShader, canvasGLVertexSource)
	if err != nil {
		return 0, err
	}
	fragmentShader, err := compileGPUShader(glFragmentShader, canvasGLFragmentSource)
	if err != nil {
		glDeleteShader(vertexShader)
		return 0, err
	}
	program := glCreateProgram()
	glAttachShader(program, vertexShader)
	glAttachShader(program, fragmentShader)
	glLinkProgram(program)
	glDeleteShader(vertexShader)
	glDeleteShader(fragmentShader)
	var status int32
	glGetProgramiv(program, glLinkStatus, &status)
	if status == 0 {
		return 0, fmt.Errorf("link canvas GPU program: %s", programLog(program))
	}
	return program, nil
}

func (gpu *gpuContext) canvasGLInit() error {
	st := &gpu.canvas
	if st.program != 0 {
		return nil
	}
	program, err := linkCanvasGLProgram()
	if err != nil {
		return err
	}
	st.program = program
	st.sizeLoc = glGetUniformLocation(program, cString("uSize"))
	st.edgesLoc = glGetUniformLocation(program, cString("uEdges"))
	st.countLoc = glGetUniformLocation(program, cString("uCount"))
	st.colorLoc = glGetUniformLocation(program, cString("uColor"))
	st.modeLoc = glGetUniformLocation(program, cString("uMode"))
	st.halfLoc = glGetUniformLocation(program, cString("uHalf"))
	st.evenLoc = glGetUniformLocation(program, cString("uEven"))
	glGenVertexArrays(1, &st.vao)
	glBindVertexArray(st.vao)
	glGenBuffers(1, &st.vbo)
	glBindBuffer(glArrayBuffer, st.vbo)
	glEnableVertexAttribArray(0)
	glVertexAttribPointer(0, 2, glFloat, false, 8, 0)
	glGenBuffers(1, &st.edgeBuf)
	glGenTextures(1, &st.edgeTex)
	glBindTexture(glTextureBuffer, st.edgeTex)
	glTexBuffer(glTextureBuffer, glRGBA32F, st.edgeBuf)
	glGenFramebuffers(1, &st.fbo)
	glBindVertexArray(0)
	st.versions = make(map[string]int)
	st.sizes = make(map[string][2]int)
	gpu.renderer.canvasGPU = true
	return nil
}

// renderCanvases draws canvas commands into persistent textures before the
// frame's main pass; the main pass then shows them as image quads.
func (gpu *gpuContext) renderCanvases(commands []renderCommand) {
	st := &gpu.canvas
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
		w := max(1, int(math.Ceil(float64(payload.W)*gpu.renderer.scale)))
		h := max(1, int(math.Ceil(float64(payload.H)*gpu.renderer.scale)))
		if tex, ok := gpu.imageTextures[key]; ok && st.versions[key] == payload.V && st.sizes[key] == [2]int{w, h} && tex != 0 {
			continue
		}
		if err := gpu.canvasGLInit(); err != nil {
			return
		}
		var tex uint32
		if old, ok := gpu.imageTextures[key]; ok && st.sizes[key] == [2]int{w, h} && old != 0 {
			tex = old
		} else {
			if ok {
				gpu.evictImage(key)
			}
			glGenTextures(1, &tex)
			glBindTexture(glTexture2D, tex)
			glTexParameteri(glTexture2D, glTextureMinFilter, glLinear)
			glTexParameteri(glTexture2D, glTextureMagFilter, glLinear)
			glTexParameteri(glTexture2D, glTextureWrapS, glClampToEdge)
			glTexParameteri(glTexture2D, glTextureWrapT, glClampToEdge)
			glTexImage2D(glTexture2D, 0, glRGBA8, int32(w), int32(h), 0, glRGBA, glUnsignedByte, 0)
			gpu.imageTextures[key] = tex
		}
		glBindFramebuffer(glFramebuffer, st.fbo)
		glFramebufferTexture2D(glFramebuffer, glColorAttachment, glTexture2D, tex, 0)
		glViewport(0, 0, int32(w), int32(h))
		if !payload.Append {
			glClearColor(0, 0, 0, 0)
			glClear(glColorBufferBit)
		}
		glDisable(glScissorTest)
		glEnable(glBlend)
		glUseProgram(st.program)
		glUniform2f(st.sizeLoc, float32(w), float32(h))
		glUniform1i(st.edgesLoc, 0)
		glActiveTexture(glTexture0)
		glBindTexture(glTextureBuffer, st.edgeTex)
		glBindVertexArray(st.vao)
		glBindBuffer(glArrayBuffer, st.vbo)
		for _, op := range canvasGPUOps(&payload, gpu.renderer.scale) {
			if len(op.edges) > 0 {
				glBindBuffer(glArrayBuffer, st.edgeBuf)
				glBufferData(glArrayBuffer, uintptr(len(op.edges)*4), uintptr(unsafe.Pointer(&op.edges[0])), glDynamicDraw)
				glBindTexture(glTextureBuffer, st.edgeTex)
				glTexBuffer(glTextureBuffer, glRGBA32F, st.edgeBuf)
				glBindBuffer(glArrayBuffer, st.vbo)
			}
			if op.mode == canvasModeClear {
				glBlendFunc(glZero, glOneMinusSrcAlpha)
			} else {
				glBlendFunc(glOne, glOneMinusSrcAlpha)
			}
			glUniform1i(st.countLoc, int32(len(op.edges)/4))
			glUniform4f(st.colorLoc, op.color[0], op.color[1], op.color[2], op.color[3])
			glUniform1f(st.modeLoc, op.mode)
			glUniform1f(st.halfLoc, op.half)
			glUniform1f(st.evenLoc, op.even)
			glBufferData(glArrayBuffer, uintptr(len(op.quad)*4), uintptr(unsafe.Pointer(&op.quad[0])), glDynamicDraw)
			glDrawArrays(glTriangles, 0, 6)
		}
		st.versions[key] = payload.V
		st.sizes[key] = [2]int{w, h}
	}
	for key := range st.versions {
		if !seen[key] {
			gpu.evictImage(key)
		}
	}
	if st.fbo != 0 {
		glBindFramebuffer(glFramebuffer, 0)
		glBindVertexArray(0)
		glBlendFunc(glSrcAlpha, glOneMinusSrcAlpha)
	}
}
