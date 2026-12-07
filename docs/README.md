---
home: true
title: VueDraw
heroImage: /vuedraw-logo.png
heroAlt: VueDraw
heroHeight: 220
heroText: VueDraw
tagline: Experimental desktop UI with Vue SFC, goja, and a lightweight native Go host.
actions:
  - text: Get started
    link: /guide/getting-started.html
    type: primary
  - text: Components
    link: /components/
    type: secondary
features:
  - title: One page per component
    details: Docs keep each control on its own page with a focused WASM demo — no mega-gallery dump.
  - title: Same engine in the browser
    details: Live demos boot the real goja + internal/ui stack through the js/wasm host when assets are built.
  - title: Native shell APIs
    details: File dialogs, system menu, tray, and multi-window Model A are documented under Shell APIs.
footer: VueDraw is an experiment. APIs may change without notice.
---

::: warning Experiment
VueDraw is not production-ready. There is no API stability, platform support, or rendering guarantee.
:::

## Where to go next

- [Getting started](/guide/getting-started.md) — scaffold an app and run the Counter example
- [Native shell overview](/shell/) — dialogs, menu, tray, multi-window
- [Components](/components/) — per-component pages with optional WASM embeds
