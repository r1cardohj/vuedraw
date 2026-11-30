# 自研桌面后端

goja + purego + 自研 OpenGL GPU Renderer + Win32。

```bash
npm run dev
npm run build
```

当前 Counter 实测：Release 构建为秒级，Windows GPU 模式工作集约 73.5 MB，私有内存约 50 MB，静止时无持续 CPU 增量。

绘制命令、平台边界和后续 Linux/macOS 策略见 `docs/desktop.md`。
