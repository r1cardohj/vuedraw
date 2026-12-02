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

- `packages/cli/`：提供应用级 `dev` 和 `build` 命令，调用 Vite 并构建应用 Go 模块；读取 `vuedraw.config.json`，将初始窗口配置注入 bundle。默认 Release 构建生成临时 `go:embed` 源文件并产出单 exe，`--split` 保留外部 `app.js`。
- `packages/renderer-desktop/`：实现 `RenderHost`，传递视口、文本测量和绘制命令。
- `vuedraw.go` / `bundle.go`：公开 Go 库，`NewApp`/`App.Run` 两段式 API 与 bundle 加载（外部文件、go:embed、exe 追加）。应用级 CLI 的单文件构建使用 go:embed，预编译通用 Host 仍支持 exe 追加。
- `internal/host/bridge.go`：goja 运行时与 Native Bridge。
- `internal/host/render.go`：共享命令、字体测量和字体资源。
- `internal/host/gpu_windows.go`：OpenGL shader、GPU 纹理和文本字形缓存。
- `internal/host/window_windows.go`：Win32 窗口、消息循环、输入与 GPU 呈现。
- `internal/host/platform.go`：平台窗口接口。
- `cmd/vuedraw-host/`：通用 Host 入口，支持 `-app` / `-reload`，可 `go run` 直跑 bundle。

## Native Bridge

原生函数：

- `configureWindow(configJson) -> void`：在创建窗口前应用 bundle 中的初始标题和尺寸，显式 Go `Options` 优先。
- `getViewport() -> string`
- `measureText(text, fontSize, fontWeight) -> string`
- `render(frameJson) -> void`
- `log(level, message) -> void`
- `invoke(method, payload) -> Promise<string>`

`invoke` 在 goroutine 中执行原生方法，结果通过 Win32 消息回到 UI 线程后再 resolve/reject Promise，不在后台线程直接访问 goja。

当前方法：

- `os.getInfo`：平台和架构。
- `fs.readFile` / `fs.writeFile`：UTF-8 或 Base64 文件读写。
- `fs.readDirectory` / `fs.mkdir` / `fs.remove` / `fs.exists`：目录和生命周期操作。
- `http.fetch`：HTTP 方法、headers、文本 body、超时及响应文本/Base64。

文件路径支持 `appData`、`cwd`、`absolute` 三种基准，前两种拒绝绝对路径和越界路径。

## 自定义 Go commands

应用根目录的 `vuedraw.config.json` 声明初始窗口标题和尺寸。CLI 校验后将其写入 bundle，普通构建与单 exe 构建共享同一配置；`main.go` 中非零的 `vuedraw.Options` 字段优先。窗口内部的尺寸和布局仍由 Vue/CSS 控制。

公开模块 `github.com/r1cardohj/vuedraw/native` 提供 command registry。应用本身是一个 Go 主模块：`main.go` 调用 `vuedraw.NewApp`/`App.Run`，`commands.go` 在 `init` 中通过 `native.Register` 注册 JSON 输入输出的 handler。CLI 在应用目录执行 `go mod tidy && go build`，依赖、go.sum 和第三方库全部走 Go 原生机制，不发行预编译宿主二进制。修改 Go 代码后需要重新构建或重启 dev，Vue HMR 不需要重新编译 Go。
Go 回调 JavaScript：

- `__vuedrawDesktop.dispatchPointer(type, x, y)`
- `__vuedrawDesktop.keyDown(key)`
- `__vuedrawDesktop.textInput(utf16CodeUnit)`
- `__vuedrawDesktop.resize()`

## 文本输入

直接按键经 `WM_CHAR` 逐 UTF-16 码元分发。输入法提交经 `WM_IME_COMPOSITION`（`GCS_RESULTSTR`）从 imm32 取出结果串，同样按 UTF-16 码元分发。渲染帧携带焦点输入框的 caret 坐标（布局盒 + 光标前文本宽度 + 字号），组字开始时经 `ImmSetCompositionWindow` / `ImmSetCandidateWindow` 将候选窗定位到光标处。组字串由应用自绘：`WM_IME_SETCONTEXT` 清除 `ISC_SHOWUICOMPOSITIONWINDOW` 屏蔽 imm32 默认绘制，`GCS_COMPSTR` 经自有文本管线以应用字体渲染在光标处并加下划线。

## GPU 绘制

矩形和圆角通过 OpenGL 3.3 shader 绘制。文本按单字形栅格化：每个（字符、字号、字体）组合只 rasterize 一次，存入 1024×1024 的 R8 atlas 页（shelf 装箱），字符串由逐字形 quad 拼装绘制。字形缓存按字节预算（8MB）做 LRU：超预算时整页淘汰最久未用的 atlas 页并删除其 GPU 纹理。测量与绘制统一使用逐字形 advance（不含 kerning）。

嵌入的 Inter 字体缺字时（如 CJK），按平台加载系统字体回退：Windows 依次尝试微软雅黑、宋体、黑体等，macOS 尝试苹方，Linux 尝试 Noto Sans CJK / 文泉驿。文本按字形归属切分为 run，逐 run 测量与绘制，基线对齐。

系统库通过 purego 注册和调用，不需要 CGo。当前 Windows 实测 GPU 模式工作集约 73.5 MB，私有内存约 50 MB；空闲消息循环不产生持续 CPU 增量。

## 多平台策略

当前 `CGO_ENABLED=0` 可以编译 Windows、Linux 和 macOS 目标，但 Linux/macOS 仍是平台桩，不代表已有可运行窗口。

后续实现计划：

- Linux：X11/Wayland + EGL 或 Vulkan。
- macOS：Cocoa + Metal。
- 所有平台复用 RenderCommand、字体和 GPU 资源模型。

macOS 签名、公证及各平台实际兼容性仍需对应系统验证。
