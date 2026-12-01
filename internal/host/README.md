# 自研桌面后端

goja + purego + 自研 OpenGL GPU Renderer + Win32。

本目录是 `github.com/r1cardohj/vuedraw` 模块的内部宿主实现，公开 API 在仓库根的 `vuedraw.go`（`NewApp` / `App.Run`）。预编译 Host 入口在 `cmd/vuedraw-host/`。

```bash
npm run dev
npm run build
apps/counter/dist/desktop/counter.exe
```

应用命令由 `@vuedraw/cli` 提供，桌面宿主和 bundle 路径不需要手动管理。开发模式使用外部 `app.js`，纯样式修改只更新样式并重绘，SFC 模板修改会原地重渲染，脚本修改会重载对应组件（包括根组件），其他模块修改则重载整个应用。构建失败时保留当前应用。默认发布构建复制预编译 Host，需一起分发 `counter.exe` 和 `app.js`，不要求应用开发者安装 Go。使用 `--single` 可将 bundle 追加到 Host，生成单个独立 exe。`"host": "go"` 模式直接构建应用自己的 Go 模块。高级场景仍可通过 `-app` 指定外部 bundle。

当前 Counter 实测：Release 构建为秒级，Windows GPU 模式工作集约 73.5 MB，私有内存约 50 MB，静止时无持续 CPU 增量。

绘制命令、平台边界和后续 Linux/macOS 策略见 `docs/desktop.md`。
