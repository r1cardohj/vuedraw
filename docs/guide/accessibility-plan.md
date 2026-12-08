# Accessibility implementation plan

::: warning Proposed plan
This document describes planned work, not currently available APIs. VueDraw does not yet expose an accessibility tree or integrate with platform assistive technologies.
:::

## Purpose

VueDraw paints its own interface instead of using a browser DOM or native controls. Visual rendering alone therefore does not give assistive technologies enough information to understand and operate an application.

The next accessibility milestone should prove one complete path from a Vue component to keyboard interaction and a platform accessibility client. That vertical slice will establish the architecture and component conventions before support is expanded across the toolkit.

The primary goals are to:

- make every interactive workflow available without a pointer;
- expose control roles, names, states, and values to assistive technologies;
- keep native focus, VueDraw focus, and component state synchronized;
- give future components a reusable accessibility contract;
- validate the approach with a real application and a real screen reader.

## Scope

The first vertical slice covers:

- focus ownership and deterministic keyboard navigation;
- a platform-neutral semantic representation derived from the UI tree;
- Button, Text, Input, CheckBox, and Dialog;
- the Todo example;
- Windows UI Automation and Narrator.

macOS support and the remaining components should reuse the resulting contracts, but they are not prerequisites for the first slice.

The first slice does not attempt to:

- reproduce the complete WAI-ARIA specification;
- support every screen reader or accessibility client;
- turn the documentation-only WASM host into a production web accessibility runtime;
- solve text scaling, contrast, reduced motion, captions, and every other accessibility concern in one milestone;
- promise a stable public API before the native prototype has validated the design.

## Design principles

### Semantics are independent of painting

A painted rectangle must not be treated as a button merely because it looks like one. Components must provide explicit semantics, while layout and paint continue to consume the same underlying UI tree.

### Stable node identity connects the systems

The semantic representation should use the existing stable node IDs so that focus, native accessibility objects, Vue updates, and layout bounds refer to the same logical element across frames.

### Components provide accessible defaults

Built-in components should derive useful roles, names, states, and values automatically. Applications should be able to supply or override accessible labels and descriptions without recreating component behavior.

### Focus has one authoritative owner per window

The proposed design makes the platform-neutral Go UI layer authoritative for focused node identity. Vue components can request focus and observe focus changes, but asynchronous component updates must not silently move focus elsewhere.

### Keyboard behavior is part of each component contract

Keyboard support, focus appearance, semantics, and state announcements belong in the component's tests and documentation. They are not optional follow-up work after visual implementation.

## Workstreams

### 1. Define the semantic contract

Define a small platform-neutral model before implementing a native bridge. It should represent:

- role;
- accessible name and optional description;
- current value where applicable;
- states such as disabled, focused, checked, expanded, and selected;
- focusability and supported actions;
- stable node ID, parent relationship, and current bounds.

Start with roles needed by the vertical slice rather than a large speculative role list. Specify how text content contributes to an accessible name and which component properties take precedence over inferred content.

Public Vue property names and TypeScript types should be reviewed in the implementation PR. The prototype should not accidentally establish compatibility requirements through naming alone.

### 2. Implement focus and keyboard navigation in the UI core

Add per-window focus state and deterministic traversal to `internal/ui`:

- `Tab` and `Shift+Tab` traverse eligible controls in document order;
- disabled, hidden, and non-focusable nodes are skipped;
- focusing an off-screen control scrolls it into view where possible;
- programmatic focus requests validate that the target still exists and can receive focus;
- deleting the focused node produces a defined recovery behavior;
- pointer interaction can update focus without creating competing focus owners;
- multiple windows maintain independent focus state;
- native window deactivation does not destroy the logical focus target.

Route keyboard events through the focused control and define the order between component handling and default navigation. A component must be able to consume a key without also triggering global `Tab` traversal or window-level commands.

Add a focus-visible state and a default visible indicator. Styling may customize the indicator, but a component must not become visually indistinguishable when focused.

### 3. Derive and update the accessibility representation

Build a semantic view from the same nodes used for layout and interaction. It should:

- preserve stable IDs across Vue reconciliation and repainting;
- update bounds after layout without recreating logical objects unnecessarily;
- omit purely decorative and hidden content;
- report focused, checked, value, and expanded state changes explicitly;
- avoid emitting duplicate notifications during a single UI update.

Keep this layer platform-neutral and testable without UI Automation or AppKit. The native prototype can then decide whether providers should query this representation on demand, receive snapshots, or use a combination of both.

### 4. Establish component behavior

Implement the vertical-slice components together rather than treating semantics and keyboard input as separate features.

| Component | Initial required behavior |
| --- | --- |
| Text | Expose readable text and its relationship to the associated control where applicable. |
| Button | Expose role, name, disabled state, and invoke action; support `Enter` and `Space`; show focus. |
| Input | Expose role, label, value, disabled state, and text editing; preserve existing IME behavior; support native text selection and caret access in the platform bridge. |
| CheckBox | Expose role, name, checked state, and toggle action; support `Space`; announce state changes. |
| Dialog | Expose role and name; move focus inside on open; contain `Tab` navigation; support `Escape` when dismissible; restore focus on close. |

Component tests must cover both property-to-semantic mapping and actual keyboard behavior.

### 5. Build the Windows UI Automation vertical slice

Implement the smallest native provider surface that allows Narrator and UI Automation clients to discover and operate the vertical-slice controls.

The prototype must address:

- provider lifetime tied to stable VueDraw node identity;
- navigation among semantic objects;
- current bounds in native screen coordinates;
- bidirectional focus synchronization;
- invoke, toggle, value, and selection-related patterns required by the chosen controls;
- property-change and structure-change notifications;
- removal of providers when nodes disappear;
- behavior when the native window loses or regains focus.

Do not generalize every UI Automation control pattern up front. Add patterns only when a supported component needs them and has corresponding platform-neutral tests.

### 6. Validate with the Todo example

The Todo example should become the accessibility acceptance application. A user must be able to:

1. start the application and discover the current control with Narrator;
2. reach the input, enter a task, and add it without a mouse;
3. move through tasks and hear each task's relevant state;
4. toggle and delete a task using the keyboard;
5. open and dismiss any included dialog with predictable focus behavior;
6. continue after list updates without losing focus unexpectedly.

The acceptance pass should also verify disabled controls, empty states, window focus changes, and removal of the currently focused item.

## Testing strategy

Each implementation stage should include automated tests at the lowest level that can detect the behavior:

- TypeScript tests for component semantics, labels, states, and keyboard events;
- Go tests for traversal order, focus recovery, dialog containment, multi-window isolation, and semantic updates;
- native bridge tests for provider lifetime, property mapping, coordinate conversion, and event dispatch;
- Windows automation tests that query the UI Automation tree and invoke controls rather than relying on screenshots;
- a documented manual Narrator checklist for announcements and interaction quality.

Manual screen-reader validation remains necessary because a technically correct provider tree does not guarantee understandable announcements.

When macOS work begins, add equivalent AppKit-facing tests and a VoiceOver checklist instead of assuming that Windows validation implies macOS correctness.

## Delivery sequence

### Milestone A: keyboard and semantic foundation

Deliver the focus model, keyboard behavior, semantic contract, and component tests for Button, Text, Input, CheckBox, and Dialog. Update Todo so its primary workflow is keyboard-operable with visible focus.

### Milestone B: Windows assistive-technology support

Deliver the UI Automation bridge and validate the same Todo workflow with Narrator. This milestone completes the first end-to-end accessibility slice.

### Milestone C: expand from proven contracts

Add macOS `NSAccessibility` support, then extend keyboard and semantic coverage to Switch, Slider, Select, ScrollView, VirtualList, Popper, Toast, tabs or accordion patterns, and remaining interactive components. Prioritize controls used by real examples over completing a role checklist.

Only after the vertical slice should broader work such as text scaling, high-contrast behavior, reduced motion preferences, and richer document semantics be scheduled as separate milestones.

## Decisions to resolve during implementation

- Final Vue-facing property names and TypeScript types for labels, descriptions, roles, and states.
- The exact focus recovery rule when the focused node is removed.
- Pointer-versus-keyboard heuristics for focus-visible styling.
- On-demand native providers versus pushed semantic snapshots, or a hybrid approach.
- The minimum text editing and selection interfaces required by UI Automation for Input.
- How labelled-by and described-by relationships should reference other VueDraw nodes.
- Which notifications should be coalesced during high-frequency updates.

These decisions should be recorded in the relevant implementation PRs with test cases that preserve the chosen behavior.

## Definition of done for the first vertical slice

The first accessibility slice is complete when:

- Todo's primary workflow is fully keyboard-operable;
- every interactive control in that workflow has a visible focus indicator;
- focus behavior is defined across updates, deletion, dialogs, and window activation;
- Narrator exposes useful roles, names, states, and values;
- invoke, toggle, editing, and dismissal actions remain synchronized with Vue state;
- automated platform-neutral and Windows bridge tests cover the supported behavior;
- component and application documentation describe both usage and current limitations;
- unsupported components and platforms are identified explicitly rather than presented as accessible by implication.
