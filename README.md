# VueDraw

使用 Vue SFC 和自定义渲染器驱动 CanvasKit 的最小实现。

## 运行

```bash
npm install
npm run dev
```

打开终端输出的本地地址。Counter 示例支持点击 `+1` 更新计数。

```bash
npm run typecheck
npm run build
```

## 当前实现

- `@vue/runtime-core` 自定义渲染器与 Host 节点树
- Vue SFC 的 `<template>`、`<script setup>` 和组件 HMR
- `View`、`Text`、`Button` 全局组件
- 简单 class 样式和行内样式对象
- 基础 row/column Flex、gap、对齐、尺寸和 padding
- CanvasKit 矩形、圆角和文本绘制
- 指针命中测试与 click 事件分发
- 窗口尺寸变化后重新布局和绘制

## SFC 样式

`build/vite-plugin-vuedraw.ts` 将 SFC 的简单 class 规则编译为内部样式注册，不注入 CSSOM。目前仅支持 `Style` 接口声明的属性；复杂选择器、scoped 样式和未知属性会在构建时警告。

## 浏览器冒烟检查

先启动开发服务器，以及监听 9222 端口的 Chrome，再运行：

```bash
npm run test:smoke
```

可通过 `APP_URL` 和 `CDP_URL` 覆盖默认地址。脚本会点击 Counter、检查画面变化，并在系统临时目录保存点击前后的截图。

## 目录

```text
packages/core/                  Vue 自定义渲染器、布局、样式、事件
packages/renderer-interface/    Host、布局与绘制命令接口
packages/renderer-canvaskit/    CanvasKit 浏览器后端
packages/components/            View、Text、Button
apps/counter/                   Vue SFC 示例
build/                          Vite 样式编译适配
```

当前后端会整帧重绘；脏区域更新、完整 Flex、复杂样式、输入组件和桌面 JS 运行时留待后续阶段。
