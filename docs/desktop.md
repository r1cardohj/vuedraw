# 自研 Go 桌面后端

当前后端优先满足零 CGo、单机交叉编译、低资源占用和 GPU 绘制，不包含浏览器支持。

```text
App.vue
  → Vite / plugin-vue
  → Application bundle（app.js）
  → goja
  → renderer-desktop
  → Native Bridge
  → RenderCommand
  → 自研 GPU Renderer
  → WGL / OpenGL
  → Win32 窗口
```

## 模块边界

- `packages/cli/`：提供应用级 `dev` 和 `build` 命令，调用 Vite、桌面构建及发布 bundle 嵌入。
- `packages/renderer-desktop/`：实现 `RenderHost`，传递视口、文本测量和绘制命令。
- `desktop/bridge.go`：应用 bundle 加载、goja 运行时与 Native Bridge。
- `desktop/render.go`：共享命令、字体测量和字体资源。
- `desktop/gpu_windows.go`：OpenGL shader、GPU 纹理和文本字形缓存。
- `desktop/window_windows.go`：Win32 窗口、消息循环、输入与 GPU 呈现。
- `desktop/platform.go`：平台窗口接口。

## Native Bridge

原生函数：

- `getViewport() -> string`
- `measureText(text, fontSize, fontWeight) -> string`
- `render(frameJson) -> void`
- `log(level, message) -> void`

Go 回调 JavaScript：

- `__vuedrawDesktop.dispatchPointer(type, x, y)`
- `__vuedrawDesktop.keyDown(key)`
- `__vuedrawDesktop.textInput(utf16CodeUnit)`
- `__vuedrawDesktop.resize()`

## GPU 绘制

矩形和圆角通过 OpenGL 3.3 shader 绘制。文本由 `x/image/font` 在 CPU 上生成字形位图，再以 R8 纹理交给 GPU 绘制；纹理按文本、字号和字重缓存。

系统库通过 purego 注册和调用，不需要 CGo。当前 Windows 实测 GPU 模式工作集约 73.5 MB，私有内存约 50 MB；空闲消息循环不产生持续 CPU 增量。

## 多平台策略

当前 `CGO_ENABLED=0` 可以编译 Windows、Linux 和 macOS 目标，但 Linux/macOS 仍是平台桩，不代表已有可运行窗口。

后续实现计划：

- Linux：X11/Wayland + EGL 或 Vulkan。
- macOS：Cocoa + Metal。
- 所有平台复用 RenderCommand、字体和 GPU 资源模型。

macOS 签名、公证及各平台实际兼容性仍需对应系统验证。
