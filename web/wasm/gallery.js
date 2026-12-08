import { ensureWasm, mount } from './presenter.js'

const components = [
  { name: 'button', title: 'Button', description: '点击、禁用态', height: 130 },
  { name: 'text', title: 'Text', description: '字号、字重、颜色、中英混排', height: 210 },
  { name: 'canvas', title: 'Canvas', description: '矢量 path / fill / stroke', height: 300 },
  { name: 'checkbox', title: 'CheckBox', description: '受控勾选', height: 210 },
  { name: 'switch', title: 'Switch', description: 'Liquid Glass 开关', height: 130 },
  { name: 'slider', title: 'Slider', description: '原生拖拽受控滑块', height: 210 },
  { name: 'progress', title: 'Progress', description: '确定与不确定进度', height: 210 },
  { name: 'select', title: 'Select', description: 'macOS 风格弹出菜单', height: 320 },
  { name: 'tooltip', title: 'Tooltip', description: '悬停提示，自动翻转', height: 170 },
  { name: 'popper', title: 'Popper', description: '通用锚点定位 + MenuItem', height: 260 },
  { name: 'toast', title: 'Toast', description: '顶部堆叠玻璃通知', height: 220 },
  { name: 'dialog', title: 'Dialog', description: '模态警报框', height: 240 },
  { name: 'collapse', title: 'Collapse', description: '高度插值展开收起', height: 220 },
  { name: 'accordion', title: 'Accordion', description: '互斥展开', height: 280 },
  { name: 'scrollview', title: 'ScrollView', description: '平滑滚动', height: 360 },
  { name: 'virtuallist', title: 'VirtualList', description: '1000 行虚拟化列表', height: 330 },
  { name: 'transition', title: 'VTransition', description: '进出场动画', height: 220 },
  { name: 'transitiongroup', title: 'TransitionGroup', description: '列表错峰增删', height: 300 },
]

const nav = document.querySelector('#nav')
const main = document.querySelector('#main')

for (const component of components) {
  const anchor = document.createElement('a')
  anchor.href = `#${component.name}`
  anchor.textContent = component.title
  nav.append(anchor, ' ')

  const section = document.createElement('section')
  section.id = component.name
  section.innerHTML = `
    <h2>${component.title}</h2>
    <p>${component.description} · <code>web/demos/components/${component.title}Demo.vue</code></p>
    <canvas id="demo-${component.name}" style="height:${component.height}px"></canvas>
  `
  main.append(section)
}

const observer = new IntersectionObserver((entries) => {
  for (const entry of entries) {
    if (!entry.isIntersecting) continue
    const name = entry.target.id.replace(/^demo-/, '')
    observer.unobserve(entry.target)
    mount(entry.target.id, 'bundles/demos.js', { __vuedrawDemo: name })
  }
}, { rootMargin: '200px' })

for (const component of components) {
  observer.observe(document.getElementById(`demo-${component.name}`))
}

ensureWasm().catch((error) => console.error('wasm boot failed', error))
