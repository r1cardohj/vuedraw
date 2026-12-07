# VueDraw docs site

VuePress 2 site for VueDraw. Source lives in `docs/`; config in `docs/.vuepress/`.

## Preview

```bash
# from repo root
npm install --legacy-peer-deps   # VuePress theme peer pin is loose on npm
npm run build:wasm               # Go js/wasm + demo bundles
npm run docs:dev                 # http://localhost:8080
```

Production static build:

```bash
npm run docs:build               # output: docs/.vuepress/dist
```

GitHub Pages (project site) sets `VUEDRAW_DOCS_BASE=/vuedraw/` in `.github/workflows/pages.yml` so asset and route prefixes match `https://r1cardohj.github.io/vuedraw/`. Local preview keeps `base: '/'`.

**One-time enable (repo owner):** GitHub → **Settings** → **Pages** → **Build and deployment** → **Source** = **GitHub Actions**. After that, every push to `master` runs `Deploy docs`.

`docs:dev` / `docs:build` run `docs:prepare` first, which copies `web/wasm` artifacts into `docs/.vuepress/public/wasm` for per-page `<WasmDemo>` embeds.

## Layout rules

- Intro / getting started under `docs/guide/`
- Native shell APIs under `docs/shell/` (one concern per page)
- **One component per page** under `docs/components/` — no homepage mega-gallery
