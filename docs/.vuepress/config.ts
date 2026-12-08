import { viteBundler } from '@vuepress/bundler-vite'
import { defaultTheme } from '@vuepress/theme-default'
import { defineUserConfig } from 'vuepress'

const components = [
  ['Button', '/components/button.html'],
  ['Text', '/components/text.html'],
  ['CheckBox', '/components/checkbox.html'],
  ['Switch', '/components/switch.html'],
  ['Slider', '/components/slider.html'],
  ['Progress', '/components/progress.html'],
  ['Select', '/components/select.html'],
  ['Tooltip', '/components/tooltip.html'],
  ['Popper', '/components/popper.html'],
  ['Toast', '/components/toast.html'],
  ['Dialog', '/components/dialog.html'],
  ['Collapse', '/components/collapse.html'],
  ['Accordion', '/components/accordion.html'],
  ['ScrollView', '/components/scroll-view.html'],
  ['VirtualList', '/components/virtual-list.html'],
  ['VTransition', '/components/transition.html'],
  ['TransitionGroup', '/components/transition-group.html'],
] as const

// GitHub Pages project site lives at /vuedraw/; local preview keeps '/'.
const docsBase = process.env.VUEDRAW_DOCS_BASE || '/'

export default defineUserConfig({
  lang: 'en-US',
  title: 'VueDraw',
  description: 'Experimental desktop UI framework — Vue SFC, goja, and a native Go host.',
  base: docsBase,
  // Keep the how-to as a file but out of the site nav/pages.
  pagePatterns: ['**/*.md', '!.vuepress', '!README-DOCS.md'],
  // theme-default emits nested `var(var(--…))` tokens that lightningcss minify rejects
  bundler: viteBundler({
    viteOptions: {
      build: {
        cssMinify: false,
      },
    },
  }),
  theme: defaultTheme({
    repo: 'https://github.com/r1cardohj/vuedraw',
    docsDir: 'docs',
    docsBranch: 'master',
    editLink: false,
    contributors: false,
    lastUpdated: false,
    colorModeSwitch: true,
    // Avoid theme bug when an h1 has no nested headers (children undefined).
    sidebarDepth: 0,
    navbar: [
      { text: 'Guide', link: '/guide/getting-started.html' },
      { text: 'Shell APIs', link: '/shell/' },
      { text: 'Components', link: '/components/' },
      { text: 'GitHub', link: 'https://github.com/r1cardohj/vuedraw' },
    ],
    sidebar: {
      '/guide/': [
        {
          text: 'Guide',
          children: [
            // Explicit empty children avoids a theme-default SSR crash on h1-only pages.
            { text: 'Getting started', link: '/guide/getting-started.html', children: [] },
            { text: 'Release', link: '/guide/release.html', children: [] },
            { text: 'Accessibility plan', link: '/guide/accessibility-plan.html', children: [] },
          ],
        },
      ],
      '/shell/': [
        {
          text: 'Native shell',
          children: [
            { text: 'Overview', link: '/shell/', children: [] },
            { text: 'File dialogs', link: '/shell/dialogs.html', children: [] },
            { text: 'System menu', link: '/shell/menu.html', children: [] },
            { text: 'System tray', link: '/shell/tray.html', children: [] },
            { text: 'Multi-window', link: '/shell/window.html', children: [] },
          ],
        },
      ],
      '/components/': [
        {
          text: 'Components',
          children: [
            { text: 'Index', link: '/components/', children: [] },
            ...components.map(([text, link]) => ({ text, link, children: [] as [] })),
          ],
        },
      ],
    },
  }),
})
