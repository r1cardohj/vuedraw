<template>
  <View class="shell">
  <View class="page">
    <View class="header">
      <Text class="title">Style Lab</Text>
      <Text class="subtitle">position / inset / zIndex · opacity · transform · transition · margin · min/max</Text>
    </View>

    <View class="row">
      <View class="card">
        <Text class="card-title">margin · min/max · flexGrow</Text>
        <View class="strip">
          <View class="chip chip-a" />
          <View class="chip chip-b" />
          <View class="chip chip-c" />
          <Text class="strip-label">三个色块各带 margin: 8px</Text>
        </View>
        <View class="grow-row">
          <View class="grow-a" :style="{ maxWidth: constrained ? 140 : undefined }" @layout="growA = Math.round($event.width)" />
          <View class="grow-b" @layout="growB = Math.round($event.width)" />
        </View>
        <Text class="hint">A {{ growA }}px · B {{ growB }}px（grow 1:1{{ constrained ? '，A 上限 140' : '' }}）</Text>
        <Button class="btn" @click="constrained = !constrained">{{ constrained ? '去掉 maxWidth' : '给 A 加 maxWidth 140' }}</Button>
      </View>

      <View class="card">
        <Text class="card-title">opacity（嵌套相乘）</Text>
        <View class="btn-row">
          <Button class="btn" @click="opacity = 1">100%</Button>
          <Button class="btn" @click="opacity = 0.5">50%</Button>
          <Button class="btn" @click="opacity = 0.2">20%</Button>
        </View>
        <View class="opacity-stage">
          <View class="opacity-group" :style="{ opacity }">
            <View class="opacity-red">
              <Text class="opacity-label">外层 {{ Math.round(opacity * 100) }}%</Text>
            </View>
            <View class="opacity-blue">
              <Text class="opacity-label">内层再 ×50%</Text>
            </View>
          </View>
        </View>
        <Text class="hint">文字随透明度关闭 subpixel 渲染，蓝色块实际透明度 {{ Math.round(opacity * 50) }}%</Text>
      </View>
    </View>

    <View class="row">
      <View class="card">
        <Text class="card-title">transform（命中测试跟随）</Text>
        <View class="btn-row">
          <Button class="btn" @click="transform = ''">无</Button>
          <Button class="btn" @click="transform = 'translate(36px, 14px)'">translate</Button>
          <Button class="btn" @click="transform = 'scale(1.5)'">scale 1.5</Button>
          <Button class="btn" @click="transform = 'scale(0.6)'">scale 0.6</Button>
        </View>
        <View class="stage">
          <View class="target" :style="{ transform }" @click="clicks += 1">
            <Text class="target-label">点我 +1</Text>
          </View>
          <View class="anchor" />
          <Text class="stage-label">灰色块位置不变（transform 不影响布局）</Text>
        </View>
        <Text class="hint">点击次数 {{ clicks }} · transform: {{ transform || 'none' }}</Text>
      </View>

      <View class="card">
        <Text class="card-title">absolute · inset · zIndex</Text>
        <View class="btn-row">
          <Button class="btn" @click="swapZ">交换 zIndex</Button>
          <Button class="btn" @click="overlay = !overlay">{{ overlay ? '隐藏浮层' : '弹出浮层' }}</Button>
        </View>
        <View class="stage">
          <View class="panel-a" :style="{ zIndex: zA }" @click="hit = 'A'">
            <Text class="panel-label">Panel A（z {{ zA }}）</Text>
          </View>
          <View class="panel-b" :style="{ zIndex: zB }" @click="hit = 'B'">
            <Text class="panel-label">Panel B（z {{ zB }}）</Text>
          </View>
          <View class="badge-host">
            <Text class="badge-host-label">角标</Text>
            <View class="badge" />
          </View>
          <View v-if="overlay" class="overlay">
            <Text class="overlay-label">inset: 10px 的浮层</Text>
            <Button class="btn" @click="overlay = false">关闭</Button>
          </View>
        </View>
        <Text class="hint">重叠区命中: {{ hit || '无' }} · 角标 top/right: -6px</Text>
      </View>
    </View>

    <View class="row">
      <View class="card">
        <Text class="card-title">transition（原生帧插值）</Text>
        <View class="btn-row">
          <Button class="btn" @click="moved = !moved">{{ moved ? '回到原位' : '移动 + 变色 + 半透明' }}</Button>
        </View>
        <View class="stage">
          <View
            class="transition-target"
            :style="{
              opacity: moved ? 0.35 : 1,
              transform: moved ? 'translate(120px, 20px) scale(1.2)' : 'translate(0px, 0px) scale(1)',
              backgroundColor: moved ? '#7c3aed' : '#2563eb',
              transition: 'opacity 400ms ease-in-out, transform 400ms cubic-bezier(0.2, 0, 0, 1), background-color 400ms ease',
            }"
          >
            <Text class="target-label">动画中不经过 Vue</Text>
          </View>
        </View>
        <Text class="hint">目标变化后由 Go 侧按帧插值，颜色走 Oklab</Text>
      </View>

      <View class="card">
        <Text class="card-title">spring（JS 每帧驱动）</Text>
        <View class="btn-row">
          <Button class="btn" @click="springTarget = 0">0</Button>
          <Button class="btn" @click="springTarget = 160">160</Button>
          <Button class="btn" @click="springTarget = 80">80（中途换目标）</Button>
        </View>
        <View class="stage">
          <View class="spring-target" :style="{ transform: `translate(${Math.round(springX)}px, 0px)` }" />
        </View>
        <Text class="hint">x = {{ Math.round(springX) }} · duration 500ms · bounce 0.3，中途换目标保留速度</Text>
      </View>
    </View>

    <View class="row">
      <View class="card">
        <Text class="card-title">VTransition（进出场）</Text>
        <View class="btn-row">
          <Button class="btn" @click="panel = !panel">{{ panel ? '离场' : '入场' }}</Button>
        </View>
        <View class="stage">
          <VTransition :show="panel" name="slide-up" :duration="250">
            <View class="transition-panel">
              <Text class="target-label">离场动画结束后才卸载</Text>
            </View>
          </VTransition>
        </View>
        <Text class="hint">离场中途再点入场可平滑掉头</Text>
      </View>

      <View class="card">
        <Text class="card-title">ScrollView 平滑滚动</Text>
        <View class="btn-row">
          <Button class="btn" @click="scrollY = 0">顶部</Button>
          <Button class="btn" @click="scrollY = 240">滚到 240</Button>
        </View>
        <ScrollView class="smooth-scroll" :scrollTop="scrollY" :style="{ scrollBehavior: 'smooth' }">
          <View v-for="i in 12" :key="i" class="scroll-item">
            <Text class="scroll-item-label">第 {{ i }} 行</Text>
          </View>
        </ScrollView>
        <Text class="hint">scrollTop 目标变化走原生缓动</Text>
      </View>
    </View>

    <View class="row">
      <View class="card">
        <Text class="card-title">Collapse（高度插值）</Text>
        <View class="btn-row">
          <Button class="btn" @click="collapsed = !collapsed">{{ collapsed ? '展开' : '收起' }}</Button>
        </View>
        <Collapse :open="!collapsed" :duration="250">
          <View class="collapse-content">
            <Text class="collapse-line">内容常驻挂载，状态不丢</Text>
            <Text class="collapse-line">高度 0 ↔ 测量值，裁剪揭示</Text>
            <Text class="collapse-line">Go 侧每帧插值，不经过 Vue</Text>
          </View>
        </Collapse>
        <Text class="hint">onLayout 测量自然高度作为目标</Text>
      </View>

      <View class="card">
        <Text class="card-title">width transition（侧栏）</Text>
        <View class="btn-row">
          <Button class="btn" @click="wide = !wide">{{ wide ? '收窄' : '展开' }}</Button>
        </View>
        <View class="width-stage">
          <View class="width-panel" :style="{ width: wide ? 220 : 64, transition: 'width 250ms ease-out' }" />
        </View>
        <Text class="hint">width 与 height 走同一套插值</Text>
      </View>
    </View>

    <View class="row">
      <View class="card">
        <Text class="card-title">TransitionGroup（列表错峰）</Text>
        <View class="btn-row">
          <Button class="btn" @click="addItem">添加</Button>
          <Button class="btn" @click="removeItem">删除</Button>
        </View>
        <View class="group-stage">
          <VTransitionGroup :stagger="40" :duration="200" name="slide-up">
            <View v-for="it in items" :key="it" class="group-row">
              <Text class="group-label">{{ it }}</Text>
            </View>
          </VTransitionGroup>
        </View>
        <Text class="hint">增删走 enter/leave，入场按索引错峰</Text>
      </View>

      <View class="card">
        <Text class="card-title">Accordion（互斥 Collapse）</Text>
        <Accordion initial="a">
          <AccordionItem item-key="a" class="acc-header">
            <template #header><Text class="acc-title">Section A</Text></template>
            <View class="acc-body"><Text class="collapse-line">Content A</Text></View>
          </AccordionItem>
          <AccordionItem item-key="b" class="acc-header">
            <template #header><Text class="acc-title">Section B</Text></template>
            <View class="acc-body"><Text class="collapse-line">Content B</Text></View>
          </AccordionItem>
        </Accordion>
        <Text class="hint">同一时刻只展开一节</Text>
      </View>
    </View>

    <View class="row">
      <View class="card">
        <Text class="card-title">Draggable（滑动删除）</Text>
        <View class="group-stage">
          <VTransitionGroup :stagger="0" :duration="200">
            <View
              v-for="it in dragItems"
              :key="it"
              class="drag-row"
              :drag="{ axis: 'x', snap: [[0, 0]], duration: 300, bounce: 0.2 }"
              @dragEnd="onSwipe(it, $event)"
            >
              <Text class="group-label">{{ it }} ← 左滑删除</Text>
            </View>
          </VTransitionGroup>
        </View>
        <Text class="hint">拖拽/回弹在 Go 侧，JS 只收 dragEnd 决定删除</Text>
      </View>

      <View class="card">
        <Text class="card-title">Draggable（二维 + 边界阻尼）</Text>
        <View class="drag-stage">
          <View class="drag-ball" :drag="{ axis: 'both', bounds: { minX: 0, maxX: 260, minY: 0, maxY: 120 }, duration: 400, bounce: 0.3 }" />
        </View>
        <Text class="hint">越界阻尼，松手 spring 回边界内</Text>
      </View>
    </View>

    <View class="row">
      <View class="card">
        <Text class="card-title">Switch / Progress（Liquid Glass）</Text>
        <View class="ctl-row">
          <Switch v-model="switchOn" />
          <Text class="group-label">{{ switchOn ? 'On' : 'Off' }}</Text>
        </View>
        <Progress :value="progressValue" />
        <View class="btn-row">
          <Button class="btn" @click="progressValue = Math.min(1, progressValue + 0.25)">+25%</Button>
          <Button class="btn" @click="indeterminate = !indeterminate">{{ indeterminate ? '确定' : '不确定' }}</Button>
        </View>
        <Progress :indeterminate="indeterminate" />
        <Text class="hint">胶囊轨道 + 半透明玻璃 + vibrant 填充</Text>
      </View>

      <View class="card">
        <Text class="card-title">Slider（原生拖拽受控）</Text>
        <Slider v-model="sliderValue" :min="0" :max="100" />
        <Text class="hint">value = {{ Math.round(sliderValue) }} · 拖 knob 或点轨道</Text>
        <Slider v-model="sliderValue2" :min="0" :max="1" />
        <Text class="hint">0..1 · {{ sliderValue2.toFixed(2) }}</Text>
      </View>
    </View>

    <View class="row">
      <View class="card">
        <Text class="card-title">Text spans · underline / strikethrough</Text>
        <Text class="span-demo" :spans="decorationSpans">plain underlined struck both</Text>
        <Text class="hint">同一段落：underline · strikethrough · 两者并用</Text>
      </View>

      <View class="card">
        <Text class="card-title">Toast（玻璃通知）</Text>
        <View class="btn-row">
          <Button class="btn" @click="notify('已保存到 iCloud', 'success')">成功</Button>
          <Button class="btn" @click="notify('网络不可用', 'error')">错误</Button>
          <Button class="btn" @click="notify('新版本可用', 'info')">信息</Button>
        </View>
        <Text class="hint">顶部堆叠 · 滑入淡出 · 点击或超时消失</Text>
      </View>

      <View class="card">
        <Text class="card-title">Dialog（macOS 警报）</Text>
        <Button class="btn" @click="dialogOpen = true">打开对话框</Button>
        <Text class="hint">遮罩淡入 · 卡片上移淡入 · 点遮罩/取消关闭</Text>
      </View>
    </View>

    <View class="row">
      <View class="card">
        <Text class="card-title">Select（macOS 26 pop-up）</Text>
        <Select v-model="fruit" :options="fruitOptions" :width="200" />
        <Text class="hint">选中 {{ fruit }} · 菜单对齐选中项 · ↑↓ / Enter / Esc</Text>
      </View>

      <View class="card">
        <Text class="card-title">Tooltip（0.6s 悬停）</Text>
        <View class="btn-row">
          <Tooltip text="分享到所有设备"><Button class="btn">分享</Button></Tooltip>
          <Tooltip text="删除后不可恢复" placement="bottom"><Button class="btn">删除</Button></Tooltip>
        </View>
        <Text class="hint">连续悬停立即显示 · 点击即隐藏 · 上方无空间自动翻转</Text>
      </View>

      <View class="card">
        <Text class="card-title">Popper（通用锚点定位）</Text>
        <View class="popper-trigger" @layout="moreLayout" @click="moreOpen = !moreOpen">
          <Text class="popper-trigger-label">更多 ▾</Text>
        </View>
        <Popper v-model:open="moreOpen" :anchor="moreRect" :anchor-id="moreAnchorId" placement="bottom-start" :panel-style="popperPanelStyle">
          <MenuItem label="重命名" @select="pickMore('重命名')" />
          <MenuItem label="复制" @select="pickMore('复制')" />
          <View class="popper-sep" />
          <MenuItem label="删除" @select="pickMore('删除')" />
        </Popper>
        <Text class="hint">{{ morePicked ? '选择了「' + morePicked + '」' : '点外部或 Esc 关闭 · 事件穿透到下层' }}</Text>
      </View>
    </View>
  </View>

  <PopperHost />
  <ToastHost />
  <Dialog
    v-model="dialogOpen"
    title="删除项目？"
    message="此操作不可撤销，项目将从所有设备移除。"
    confirm-text="删除"
    cancel-text="取消"
    @confirm="notify('已删除', 'error')"
  />
  </View>
</template>

<script setup lang="ts">
import { ref, spring, type Style } from '@vuedraw/core'
import { showToast, useAnchor, type SelectOption, type ToastKind } from '@vuedraw/components'

const constrained = ref(true)
const growA = ref(0)
const growB = ref(0)

const opacity = ref(1)

const transform = ref('')
const clicks = ref(0)

const zA = ref(2)
const zB = ref(1)
const hit = ref('')
const overlay = ref(false)

const moved = ref(false)
const springTarget = ref(0)
const springX = spring(springTarget, { duration: 500, bounce: 0.3 })

const panel = ref(false)
const scrollY = ref(0)

const collapsed = ref(true)
const wide = ref(false)

const items = ref(['#1', '#2', '#3'])
let labelSeq = 3
const addItem = () => { items.value = [...items.value, `#${++labelSeq}`] }
const removeItem = () => { items.value = items.value.slice(0, -1) }

const dragItems = ref(['A', 'B', 'C'])
const onSwipe = (key: string, event: { x: number }) => {
  if (event.x < -100) dragItems.value = dragItems.value.filter((it) => it !== key)
}

const switchOn = ref(false)
const progressValue = ref(0.3)
const indeterminate = ref(false)
const sliderValue = ref(40)
const sliderValue2 = ref(0.5)

const dialogOpen = ref(false)
const notify = (message: string, kind: ToastKind) => showToast(message, { kind })

// rune ends: "plain " 6 · "underlined" 16 · " " 17 · "struck" 23 · " " 24 · "both" 28
const decorationSpans = JSON.stringify([
  { end: 6 },
  { end: 16, underline: true },
  { end: 17 },
  { end: 23, strikethrough: true },
  { end: 24 },
  { end: 28, underline: true, strikethrough: true },
])

const fruit = ref('apple')
const fruitOptions: SelectOption[] = [
  { label: '苹果', value: 'apple' },
  { label: '香蕉', value: 'banana' },
  { label: '樱桃', value: 'cherry' },
  { separator: true },
  { label: '榴莲（缺货）', value: 'durian', disabled: true },
]

const moreOpen = ref(false)
const { rect: moreRect, anchorId: moreAnchorId, update: moreLayout } = useAnchor(() => moreOpen.value)
const morePicked = ref('')
const popperPanelStyle: Style = {
  alignItems: 'stretch',
  backgroundColor: '#FFFFFFFA',
  borderRadius: 16,
  borderWidth: 1,
  borderColor: '#FFFFFF80',
  boxShadow: '0 10px 30px #00000029, 0 2px 8px #00000014',
  paddingTop: 5,
  paddingBottom: 5,
  paddingLeft: 5,
  paddingRight: 5,
  minWidth: 140,
}
const pickMore = (action: string) => {
  morePicked.value = action
  moreOpen.value = false
  notify(`已${action}`, 'info')
}

const swapZ = () => {
  const previous = zA.value
  zA.value = zB.value
  zB.value = previous
}
</script>

<style>
.shell {
  width: 100%;
  height: 100%;
  position: relative;
  flex-direction: column;
}

.page {
  width: 100%;
  flex-grow: 1;
  padding: 24px;
  background-color: #f3f4f6;
  flex-direction: column;
  gap: 16px;
  overflow-y: scroll;
}

.header {
  flex-direction: row;
  align-items: center;
  gap: 16px;
}

.title {
  color: #111827;
  font-size: 26px;
  font-weight: 600;
}

.subtitle {
  color: #6b7280;
  font-size: 13px;
}

.row {
  flex-direction: row;
  align-items: stretch;
  gap: 16px;
  flex-grow: 1;
  width: 100%;
}

.card {
  flex-grow: 1;
  background-color: #ffffff;
  border-radius: 12px;
  padding: 16px;
  flex-direction: column;
  gap: 10px;
}

.card-title {
  color: #111827;
  font-size: 16px;
  font-weight: 600;
}

.hint {
  color: #6b7280;
  font-size: 12px;
}

.span-demo {
  color: #111827;
  font-size: 18px;
  wrap: true;
  width: 100%;
}

.btn-row {
  flex-direction: row;
  gap: 8px;
}

.btn {
  padding-top: 6px;
  padding-right: 12px;
  padding-bottom: 6px;
  padding-left: 12px;
  background-color: #2563eb;
  border-radius: 8px;
  color: #ffffff;
  font-size: 13px;
}

.strip {
  flex-direction: row;
  align-items: center;
  background-color: #eef2ff;
  border-radius: 8px;
  height: 48px;
  width: 100%;
}

.chip {
  width: 28px;
  height: 28px;
  border-radius: 6px;
  margin: 8px;
}

.chip-a {
  background-color: #6366f1;
}

.chip-b {
  background-color: #8b5cf6;
}

.chip-c {
  background-color: #ec4899;
}

.strip-label {
  color: #4b5563;
  font-size: 12px;
  margin-left: 4px;
}

.grow-row {
  flex-direction: row;
  align-items: stretch;
  gap: 8px;
  height: 30px;
  width: 100%;
}

.grow-a {
  flex-grow: 1;
  background-color: #3b82f6;
  border-radius: 6px;
}

.grow-b {
  flex-grow: 1;
  background-color: #22c55e;
  border-radius: 6px;
}

.opacity-stage {
  flex-grow: 1;
  width: 100%;
  background-color: #f1f5f9;
  border-radius: 8px;
  align-items: center;
  justify-content: center;
}

.opacity-group {
  flex-direction: row;
  gap: 12px;
}

.opacity-red {
  width: 130px;
  height: 90px;
  background-color: #ef4444;
  border-radius: 10px;
  align-items: center;
  justify-content: center;
}

.opacity-blue {
  width: 130px;
  height: 90px;
  background-color: #3b82f6;
  border-radius: 10px;
  align-items: center;
  justify-content: center;
  opacity: 0.5;
}

.opacity-label {
  color: #ffffff;
  font-size: 13px;
}

.stage {
  flex-grow: 1;
  width: 100%;
  height: 190px;
  background-color: #f1f5f9;
  border-radius: 8px;
  padding: 12px;
  flex-direction: column;
}

.target {
  width: 96px;
  height: 40px;
  background-color: #f97316;
  border-radius: 8px;
  align-items: center;
  justify-content: center;
}

.target-label {
  color: #ffffff;
  font-size: 14px;
}

.transition-target {
  width: 120px;
  height: 48px;
  background-color: #2563eb;
  border-radius: 8px;
  align-items: center;
  justify-content: center;
}

.spring-target {
  width: 48px;
  height: 48px;
  background-color: #10b981;
  border-radius: 8px;
}

.transition-panel {
  width: 220px;
  height: 64px;
  background-color: #7c3aed;
  border-radius: 10px;
  align-items: center;
  justify-content: center;
}

.smooth-scroll {
  width: 100%;
  height: 150px;
  background-color: #f1f5f9;
  border-radius: 8px;
}

.scroll-item {
  height: 40px;
  padding-left: 12px;
  justify-content: center;
}

.scroll-item-label {
  color: #374151;
  font-size: 13px;
}

.collapse-content {
  width: 100%;
  padding: 12px;
  background-color: #eef2ff;
  border-radius: 8px;
  gap: 6px;
}

.collapse-line {
  color: #374151;
  font-size: 13px;
}

.width-stage {
  flex-direction: row;
  align-items: center;
  width: 100%;
  background-color: #f1f5f9;
  border-radius: 8px;
  height: 100px;
  padding: 12px;
}

.width-panel {
  height: 76px;
  background-color: #0ea5e9;
  border-radius: 8px;
}

.group-stage {
  flex-direction: column;
  gap: 6px;
}

.group-row {
  width: 100%;
  height: 28px;
  background-color: #eef2ff;
  border-radius: 6px;
  padding-left: 10px;
  justify-content: center;
}

.group-label {
  color: #374151;
  font-size: 13px;
}

.acc-header {
  padding-top: 8px;
  padding-right: 12px;
  padding-bottom: 8px;
  padding-left: 12px;
  background-color: #2563eb;
  border-radius: 8px;
  align-items: flex-start;
}

.acc-title {
  color: #ffffff;
  font-size: 13px;
}

.acc-body {
  padding: 10px;
  background-color: #f1f5f9;
  border-radius: 8px;
}

.drag-row {
  width: 100%;
  height: 36px;
  background-color: #fef3c7;
  border-radius: 6px;
  padding-left: 10px;
  justify-content: center;
}

.drag-stage {
  width: 100%;
  height: 160px;
  background-color: #f1f5f9;
  border-radius: 8px;
}

.drag-ball {
  width: 48px;
  height: 48px;
  background-color: #ef4444;
  border-radius: 24px;
}

.ctl-row {
  flex-direction: row;
  align-items: center;
  gap: 10px;
}

.anchor {
  width: 96px;
  height: 22px;
  background-color: #cbd5e1;
  border-radius: 6px;
  margin-top: 12px;
}

.stage-label {
  color: #94a3b8;
  font-size: 11px;
  margin-top: 10px;
}

.panel-a {
  position: absolute;
  left: 12px;
  top: 12px;
  width: 150px;
  height: 78px;
  background-color: #3b82f6;
  border-radius: 10px;
  padding: 10px;
}

.panel-b {
  position: absolute;
  left: 80px;
  top: 48px;
  width: 150px;
  height: 78px;
  background-color: #a855f7;
  border-radius: 10px;
  padding: 10px;
}

.panel-label {
  color: #ffffff;
  font-size: 13px;
}

.badge-host {
  position: absolute;
  right: 16px;
  top: 16px;
  width: 84px;
  height: 40px;
  background-color: #ffffff;
  border-radius: 8px;
  align-items: center;
  justify-content: center;
}

.badge-host-label {
  color: #374151;
  font-size: 12px;
}

.badge {
  position: absolute;
  top: -6px;
  right: -6px;
  width: 18px;
  height: 18px;
  background-color: #ef4444;
  border-radius: 9px;
}

.overlay {
  position: absolute;
  inset: 10px;
  background-color: #111827;
  opacity: 0.92;
  border-radius: 10px;
  align-items: center;
  justify-content: center;
  gap: 10px;
  z-index: 10;
}

.overlay-label {
  color: #ffffff;
  font-size: 15px;
}

.popper-trigger {
  flex-direction: row;
  align-items: center;
  height: 28px;
  padding-left: 10px;
  padding-right: 10px;
  background-color: #78788024;
  border-radius: 14px;
  border-width: 1px;
  border-color: #ffffff66;
}

.popper-trigger-label {
  color: #1d1d1f;
  font-size: 13px;
}

.popper-item {
  height: 30px;
  border-radius: 10px;
  padding-left: 8px;
  padding-right: 10px;
  justify-content: center;
}

.popper-item-label {
  color: #1d1d1f;
  font-size: 13px;
}

.popper-sep {
  height: 1px;
  margin-top: 4px;
  margin-bottom: 4px;
  background-color: #00000014;
}
</style>