# VueDraw

使用 Vue SFC 和自定义渲染器驱动 CanvasKit 的最小实现。

## 运行

```bash
npm install
npm run dev
```

打开终端输出的本地地址。Counter 示例支持点击 `+1` 更新计数。

桌面端使用同一个 `App.vue`，通过 QuickJS、wgpu 和 winit 运行：

```bash
npm run dev:desktop
```

也可以分别构建 JavaScript 和启动原生窗口：

```bash
npm run build:desktop
cargo run -p vuedraw-desktop-host --release
```

```bash
npm run typecheck
npm run build
cargo check --workspace
cargo test --workspace
```

## 当前实现

- `@vue/runtime-core` 自定义渲染器与 Host 节点树
- Vue SFC 的 `<template>`、`<script setup>` 和组件 HMR
- `View`、`Text`、`Button` 全局组件
- 简单 class 样式和行内样式对象
- 基础 row/column Flex、gap、对齐、尺寸和 padding
- CanvasKit 浏览器绘制后端
- wgpu 桌面 GPU 绘制与 glyphon 文本渲染
- QuickJS 桌面运行时，无需 Node
- winit 原生窗口、指针命中测试与 click 事件分发
- 窗口尺寸变化后重新布局和绘制

## SFC 样式

`build/vite-plugin-vuedraw.ts` 将 SFC 的简单 class 规则编译为内部样式注册，不注入 CSSOM。目前仅支持 `Style` 接口声明的属性；复杂选择器、scoped 样式和未知属性会在构建时警告。

## 浏览器冒烟检查

先启动开发服务器，以及监听 9222 端口的 Chrome，再运行：

```bash
npm run test:smoke
```

可通过 `APP_URL` 和 `CDP_URL` 覆盖默认地址。脚本会点击 Counter、检查画面变化，并在系统临时目录保存点击前后的截图。

Windows 桌面窗口运行后，可执行以下脚本验证点击和 resize：

```powershell
powershell -ExecutionPolicy Bypass -File scripts/desktop-smoke.ps1
```

桌面架构和桥接协议见 `docs/desktop.md`。

## 目录

```text
packages/core/                  Vue 自定义渲染器、布局、样式、事件
packages/renderer-interface/    Host、布局与绘制命令接口
packages/renderer-canvaskit/    CanvasKit 浏览器后端
packages/renderer-desktop/      QuickJS RenderHost 适配器
packages/components/            View、Text、Button
crates/renderer-wgpu/           可复用 wgpu GPU 渲染器
crates/desktop-host/            QuickJS + winit 桌面窗口
apps/counter/                   共享 Vue SFC 示例
build/                          Vite 样式编译适配
```

当前后端会整帧重绘；脏区域更新、完整 Flex、复杂样式和输入组件留待后续阶段。桌面端暂无 HMR，浏览器 wgpu WASM 适配尚未接入。
