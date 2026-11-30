# 桌面架构

桌面端复用浏览器端的 `App.vue`、Vue 自定义渲染器、布局、样式和事件系统。Vite 只在构建时生成单个 JavaScript bundle，运行时不依赖 Node。

```text
App.vue
  → Vite Desktop / plugin-vue
  → counter.js
  → QuickJS
  → renderer-desktop
  → Native Bridge
  → renderer-wgpu
  → wgpu / glyphon
  → winit 窗口
```

## 模块边界

- `packages/renderer-desktop/`：在 QuickJS 中实现 `RenderHost`，序列化视口和绘制命令，并接收原生点击与 resize 通知。
- `crates/desktop-host/`：创建 winit 窗口和 wgpu Surface，运行 QuickJS，处理原生输入并调度重绘。
- `crates/renderer-wgpu/`：平台无关的 GPU 绘制、文本测量、字体和字形图集，不依赖 winit 或 QuickJS。

## Native Bridge

当前桥接函数为：

- `getViewport() -> string`
- `measureText(text, fontSize, fontWeight) -> string`
- `render(frameJson) -> void`
- `log(level, message) -> void`

Rust 回调 JavaScript 的入口为：

- `__vuedrawDesktop.dispatchClick(x, y)`
- `__vuedrawDesktop.resize()`

JSON 是初期调试协议。后续出现性能需求时，可以替换为二进制命令缓冲区而不影响组件和布局层。

## 构建和运行

```bash
npm install
npm run build:desktop
cargo run -p vuedraw-desktop-host --release
```

也可以直接运行：

```bash
npm run dev:desktop
```

该命令仍会重新构建 JS 并以 Release 模式启动 Rust。桌面端暂时没有 HMR，修改 SFC 后需要重新构建并重启。

`counter.js` 和 Inter 字体在编译时嵌入可执行文件，程序运行时不读取外部 JS，也不启动 Node。

## GPU 绘制

当前矩形和圆角由 WGSL shader 绘制，文本由 glyphon 负责 shaping、布局、字形光栅化和纹理图集。渲染器只依赖 wgpu 的设备、队列和纹理视图，不拥有原生窗口，因此后续可由浏览器 WASM Host 复用。

当前仍是整帧重绘，尚未实现脏区域、图层缓存和设备丢失后的完整恢复。浏览器继续使用 CanvasKit，共享 wgpu 渲染器的 WASM 适配留待后续实现。

当前默认使用 OpenGL 后端，以兼容开发机的旧 Intel 驱动。可通过 `WGPU_BACKEND=dx12`、`vulkan` 或 `gl` 覆盖；其他目标平台的默认后端策略会在平台验证后调整。
