# Components

Each page covers **one** component (or a tight pair such as Popper + MenuItem) and embeds its WASM demo when assets are prepared. There is no all-in-one gallery dump on the homepage.

Live demos share the js/wasm module from PR `#10` / `web/wasm`, but each page mounts an **independent** goja + Vue instance (same isolation idea as the spike gallery).

| Component | Demo source |
| --- | --- |
| [Button](./button.md) | `web/demos/components/ButtonDemo.vue` |
| [Text](./text.md) | `web/demos/components/TextDemo.vue` |
| [Canvas](./canvas.md) | `web/demos/components/CanvasDemo.vue` |
| [CheckBox](./checkbox.md) | `web/demos/components/CheckBoxDemo.vue` |
| [Switch](./switch.md) | `web/demos/components/SwitchDemo.vue` |
| [Slider](./slider.md) | `web/demos/components/SliderDemo.vue` |
| [Progress](./progress.md) | `web/demos/components/ProgressDemo.vue` |
| [Select](./select.md) | `web/demos/components/SelectDemo.vue` |
| [Tooltip](./tooltip.md) | `web/demos/components/TooltipDemo.vue` |
| [Popper](./popper.md) | `web/demos/components/PopperDemo.vue` |
| [Toast](./toast.md) | `web/demos/components/ToastDemo.vue` |
| [Dialog](./dialog.md) | `web/demos/components/DialogDemo.vue` |
| [Collapse](./collapse.md) | `web/demos/components/CollapseDemo.vue` |
| [Accordion](./accordion.md) | `web/demos/components/AccordionDemo.vue` |
| [ScrollView](./scroll-view.md) | `web/demos/components/ScrollViewDemo.vue` |
| [VirtualList](./virtual-list.md) | `web/demos/components/VirtualListDemo.vue` |
| [VTransition](./transition.md) | `web/demos/components/TransitionDemo.vue` |
| [TransitionGroup](./transition-group.md) | `web/demos/components/TransitionGroupDemo.vue` |

Components that need keyboard/IME or native shell bridges (Input, TextArea, ContextMenu, Markdown, Link) are omitted until those wasm bridges land. Canvas/Image paint commands are presented in the browser host; relative `image.load` paths still need a fetch bridge for some demos.
