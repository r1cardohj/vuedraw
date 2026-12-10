import { bench, describe } from 'vitest'
import { defineComponent, h, nextTick, ref, type Ref } from '@vue/runtime-core'
import { createApp, type VuedrawApp } from '@vuedraw/core'
import type { NativeFrameInput, NativeTreePatch } from '@vuedraw/renderer-interface'
import { TestHost } from '../../core/test/helpers'
import { Markdown, type MdNode } from '../src/markdown'
import { Markdown as MarkdownMaster } from './fixtures/markdown.master'

/**
 * A/B benchmark for the Markdown preview pipeline.
 *
 * `branch` is packages/components/src/markdown.ts in the working tree; `master`
 * is test/fixtures/markdown.master.ts, a frozen copy of the component at master
 * (467397f). Both run in one process against the same core, native renderer and
 * dependency graph, so the only difference is the component code under test.
 *
 * markdown.parse's Go work is stubbed, but the invoke boundary still
 * JSON-encodes the whole AST and invoke() JSON-parses it — that cost is real.
 * Native layout is covered by internal/ui benchmarks and the Go parse by
 * native/markdown benchmarks.
 *
 * MARKDOWN_BENCH_IMPLS=branch,master
 * MARKDOWN_BENCH_MODES=flat,windowed   (master only has flat)
 * MARKDOWN_BENCH_BLOCKS=64,512,2048
 */
const impls = (process.env.MARKDOWN_BENCH_IMPLS ?? 'branch,master')
  .split(',')
  .map((impl) => impl.trim())
  .filter((impl): impl is Impl => impl === 'branch' || impl === 'master')
const modes = (process.env.MARKDOWN_BENCH_MODES ?? 'flat,windowed')
  .split(',')
  .map((mode) => mode.trim())
  .filter((mode): mode is Mode => mode === 'flat' || mode === 'windowed')
const blockCounts = (process.env.MARKDOWN_BENCH_BLOCKS ?? '64,512,2048')
  .split(',')
  .map(Number)
  .filter((count) => Number.isInteger(count) && count > 0)
const options = { time: 500, warmupTime: 200 }

type Impl = 'branch' | 'master'
type Mode = 'flat' | 'windowed'

const components = { branch: Markdown, master: MarkdownMaster }

function componentProps(impl: Impl, source: string, mode: Mode): Record<string, unknown> {
  const props: Record<string, unknown> = { source }
  // master has no debounceMs prop; passing it would fall through as an attr.
  if ('debounceMs' in ((components[impl] as { props?: Record<string, unknown> }).props ?? {})) {
    props.debounceMs = 0
  }
  if (impl === 'branch' && mode === 'windowed') props.windowing = true
  return props
}

interface Preview {
  app: VuedrawApp
  host: PreviewBenchmarkHost
  source: Ref<string>
  setBlocks(blocks: MdNode[]): void
}

/** Do not apply every patch to a fresh full test tree on the timed path. */
class PreviewBenchmarkHost extends TestHost {
  patchCount = 0

  constructor(private lightweight: boolean) {
    super()
  }

  override renderTree(frame: NativeFrameInput): void {
    this.frames[0] = frame
    this.frames.length = 1
  }

  override patchTree(patch: NativeTreePatch): void {
    this.patchCount++
    if (this.lightweight) {
      this.patches[0] = patch
      this.patches.length = 1
      return
    }
    super.patchTree(patch)
    this.frames[0] = this.frames.at(-1)!
    this.frames.length = 1
    this.patches[0] = patch
    this.patches.length = 1
  }

  finishSetup(): void {
    this.lightweight = true
  }
}

/**
 * Node has no requestAnimationFrame, so the component falls back to
 * setTimeout(0), which Windows timer granularity turns into ~15 ms — more than
 * the pipeline work being measured. A microtask frame keeps the same
 * rAF-driven code path with only queueing latency, identical for both trees.
 */
function installMicrotaskFrames(): void {
  const g = globalThis as { requestAnimationFrame?: typeof requestAnimationFrame }
  g.requestAnimationFrame = ((callback: FrameRequestCallback) => {
    queueMicrotask(() => callback(performance.now()))
    return 0
  }) as typeof requestAnimationFrame
}
installMicrotaskFrames()

// The frozen master component has no debounce prop: its tick busy-waits until
// 100 ms of wall clock have passed since the edit, rescheduling through rAF.
// With microtask frames that spin would dominate the measurement (~100 ms per
// iteration). A fake monotonic clock lets both components take their real code
// path while the wait costs nothing.
let virtualNow = 1_000_000
Date.now = () => (virtualNow += 101)

let parseCalls = 0

function frameNodeCount(host: PreviewBenchmarkHost): number {
  const frame = host.frames.at(-1)
  if (!frame) return 0
  const walk = (node: NativeFrameInput['roots'][number]): number =>
    1 + node.children.reduce((sum, child) => sum + walk(child), 0)
  return frame.roots.reduce((sum, root) => sum + walk(root), 0)
}

async function flush(): Promise<void> {
  // Every stage is microtask-driven here (Vue's scheduler, the invoke
  // promise, and the microtask rAF), so draining microtasks is enough and
  // avoids Windows timer/IO latency in the measurement.
  for (let i = 0; i < 8; i++) await nextTick()
}

function documentBlocks(count: number, edited = false): MdNode[] {
  // Block 2 is inside the initial window at every block count, so the windowed
  // path really patches a visible row instead of only re-keying offscreen ones.
  const editAt = Math.min(2, count - 1)
  return Array.from({ length: count }, (_, index) => {
    const changed = edited && index === editAt
    const prose = 'Markdown preview with **bold**, `code`, and enough prose to wrap differently. '
    return {
      kind: 'paragraph',
      signature: `block-${index}${changed ? '-edited' : ''}`,
      children: [{
        kind: 'text',
        text: `Paragraph ${index}. ${prose.repeat(1 + index % 3)}${changed ? 'Edited visible block.' : ''}`,
      }],
    }
  })
}

async function mountPreview(impl: Impl, count: number, mode: Mode, forEditing: boolean): Promise<Preview> {
  let current = documentBlocks(count)
  const source = ref('initial')
  globalThis.__vuedrawNative = {
    async invoke(method, _value) {
      if (method === 'markdown.parse') {
        parseCalls++
        return JSON.stringify({ kind: 'document', children: current })
      }
      return '{}'
    },
  } as typeof globalThis.__vuedrawNative

  const host = new PreviewBenchmarkHost(!forEditing)
  const app = createApp(defineComponent({
    setup: () => () => h(components[impl], componentProps(impl, source.value, mode)),
  }), host)
  app.mount()
  await flush()

  if (forEditing && impl === 'branch' && mode === 'windowed') {
    const root = host.frames.at(-1)?.roots[0]
    if (!root) throw new Error('windowed preview did not mount a root')
    host.layout(root.id, {
      x: 0,
      y: 0,
      width: 400,
      height: count * 48,
      scrollTop: 0,
      maxScrollY: count * 48,
      clipTop: 0,
      clipHeight: 240,
    })
    await flush()
  }
  host.finishSetup()
  return {
    app,
    host,
    source,
    setBlocks(blocks) { current = blocks },
  }
}

for (const impl of impls) {
  for (const mode of modes) {
    if (impl === 'master' && mode !== 'flat') continue
    for (const count of blockCounts) {
      bench(`mount/impl=${impl}/mode=${mode}/blocks=${count}`, async () => {
        const preview = await mountPreview(impl, count, mode, false)
        preview.app.unmount()
      }, options)

      describe(`edit/impl=${impl}/mode=${mode}/blocks=${count}`, () => {
        const initial = documentBlocks(count)
        const edited = documentBlocks(count, true)
        let version = 0
        let iterations = 0
        let mounted: Promise<Preview> | undefined

        // Vitest bench mode does not run describe-level beforeAll hooks, so the
        // preview is mounted on the first iteration and reused afterwards.
        const preview = () => (mounted ??= mountPreview(impl, count, mode, true))

        bench('single visible block edit', async () => {
          const p = await preview()
          const beforeParses = parseCalls
          const beforePatches = p.host.patchCount
          version ^= 1
          p.setBlocks(version === 0 ? initial : edited)
          p.source.value = version === 0 ? 'initial' : 'edited'
          await flush()
          if (process.env.MARKDOWN_BENCH_DEBUG === '1' && iterations < 4) {
            const patch = p.host.patches.at(-1)
            console.error(
              `[debug] ${impl}/${mode}/${count} it=${iterations} parses=${parseCalls - beforeParses}` +
              ` patches=${p.host.patchCount - beforePatches} nodes=${frameNodeCount(p.host)} upserts=${patch?.upserts.length}` +
              ` rebinds=${Object.keys(patch?.children ?? {}).length} removes=${patch?.removes.length}`,
            )
          }
          iterations++
        }, options)
      })
    }
  }
}
