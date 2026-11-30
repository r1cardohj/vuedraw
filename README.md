# VueDraw

使用 Vue SFC、自定义 Vue 渲染器，以及 goja + 自研纯 Go 后端运行桌面应用。

当前阶段只支持 Windows 桌面，不包含浏览器后端。

## 环境

- Node.js 22+
- Go 1.26+

## 运行

```bash
npm install
npm run dev
```

## 构建

```bash
npm run build
```

生成 `desktop/desktop.exe`，默认使用 `-trimpath -ldflags="-s -w"`。

## 当前实现

- Vue SFC、Composition API 和自定义 `@vue/runtime-core` 渲染器
- `View`、`Text`、`Button`
- 简单 class 样式、行内样式和基础 Flex
- goja 响应式更新与 Native Bridge
- 自研 OpenGL shader 矩形、圆角和 GPU 文本纹理
- Win32 窗口、点击、resize，purego 动态注册系统函数
- 系统消息驱动的按需重绘，无持续渲染循环
- 零 CGo、无第三方图形引擎
- 独立平台接口与 GPU 后端边界

## 当前实测

| 指标 | 结果 |
|---|---:|
| Release 构建 | 约 2.4 秒 |
| 桌面 exe | 约 12 MB |
| 启动后工作集 | 约 73.5 MB（GPU）/ 26.7 MB（CPU 对照） |
| 私有内存 | 约 50.0 MB（GPU）/ 28.1 MB（CPU 对照） |
| 静止 3 秒 CPU 增量 | 0 秒 |

以上为当前 Windows 开发机上的 Counter 实测，不代表所有平台的保证值。

## 检查

```bash
npm run typecheck
go -C desktop test ./...
go -C desktop vet ./...
```

运行桌面窗口后：

```powershell
powershell -ExecutionPolicy Bypass -File scripts/desktop-smoke.ps1
```

## 目录

```text
packages/core/               Vue 自定义渲染器、布局、样式、事件
packages/renderer-interface/ Host、布局与绘制命令接口
packages/renderer-desktop/   goja RenderHost 适配器
packages/components/         View、Text、Button
apps/counter/                共享 Vue SFC 示例
desktop/                     goja 与自研 Windows 后端
build/                       Vite SFC 样式编译适配
scripts/                     桌面冒烟检查
```

当前限制：Windows 使用 OpenGL 3.3；Linux/macOS 目前只有可编译的平台桩，尚无实际窗口实现；无浏览器、HMR、复杂文本输入和无障碍。后续平台与 GPU 后端扩展不改变 Vue/Core 和 Native Bridge。
