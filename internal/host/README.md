# 自研桌面后端

默认 **goja** + purego + 自研 GPU Renderer；Windows 使用 Win32/WGL/OpenGL 3.3，macOS 使用 Cocoa/CAMetalLayer/Metal，Linux 目前仅保留平台 stub。

可选 build tag **`moejs`** 将 JS 宿主切到 [moejs](https://github.com/MoeForge/moejs)（alpha）。默认无 tag 时 goja 路径不变。`js_goja.go` / `js_moejs.go` 分别实现 `__vuedrawNative` 注入与桌面回调包装。

本目录是 `github.com/r1cardohj/vuedraw` 模块的内部宿主实现，公开 API 在仓库根的 `vuedraw.go`（`NewApp` / `App.Run`）。通用 Host 入口在 `cmd/vuedraw-host/`。

```bash
npm run dev
npm run build
# Windows: examples/counter/dist/desktop/counter.exe
# macOS:   examples/counter/dist/desktop/counter
```

### moejs spike（Counter / Todo）

```bash
# Regenerate fixture bundles (optional; committed under testdata/moejs/)
npx vite build --config examples/counter/vite.desktop.config.ts
npx vite build --config examples/todo/vite.desktop.config.ts
cp examples/counter/dist/desktop/app.js internal/host/testdata/moejs/counter.js
cp examples/todo/dist/desktop/app.js internal/host/testdata/moejs/todo.js

# Headless proof (mount, click/input, patchTree, native invoke Promise)
go test -tags moejs ./internal/host -run Moejs -v

# Interactive desktop on Windows/macOS (Linux windowing is still a stub)
go -C examples/counter build -tags moejs -o counter-moejs .
go -C examples/todo build -tags moejs -o todo-moejs .
# then run the binary on a supported desktop OS
```

moejs is Apache-2.0 (+ third-party notices in its module). Only builds with `-tags moejs` link it.

应用命令由 `@vuedraw/cli` 提供，桌面宿主和 bundle 路径不需要手动管理。开发模式使用外部 `app.js`，纯样式修改只更新样式并重绘，SFC 模板修改会原地重渲染，脚本修改会重载对应组件（包括根组件），其他模块修改则重载整个应用。构建失败时保留当前应用。发布构建默认通过 `go:embed` 将 bundle 编译进应用自己的 Go 模块，生成单个独立可执行文件；`--split` 改为输出可执行文件和外部 `app.js`。使用预编译 `--host` 的单文件构建仍采用追加 bundle 的方式。高级场景可通过 `-app` 指定外部 bundle。

当前 Counter 实测：Release 构建为秒级，Windows GPU 模式工作集约 73.5 MB，私有内存约 50 MB，静止时无持续 CPU 增量。

## 原生 UI 核心

Vue 自定义 Renderer 在声明变化时提交带稳定节点 ID 的树。平台无关的 `internal/ui` 在 Go 中执行 Flex 布局、文本测量、滚动动画、滚动条拖拽、命中测试、嵌套裁剪和 display list 生成；原生事件直接驱动该引擎，滚动帧不经过 Vue 或 JSON 序列化。节点 ID 将业务点击、滚轮和布局事件映射回 Vue。

`VirtualList` 使用 Go 计算的固定行高可见区间，仅当 start/end 或 viewport 变化时更新 Vue 行内容。Input 的受控值和业务事件仍属于 Vue，Go 负责其测量、caret、UTF-16 偏移转换和裁剪。

绘制命令和平台窗口适配位于 `internal/host`。OpenGL 与 Metal 共用顶点生成、draw range 合批和 glyph atlas；Metal shader 在运行时编译，无需 Xcode Metal 命令行工具或预编译 metallib。macOS 布局使用逻辑点，drawable、scissor 和 glyph 光栅化使用 backing scale 对应的物理像素。输入法通过 IMM32（Windows）或 `NSTextInputClient`（macOS）提交，HMR、动画帧和异步 native 结果均回到各平台的 UI 主线程。
