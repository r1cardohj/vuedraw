<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { withBase } from 'vuepress/client'

const props = withDefaults(
  defineProps<{
    name: string
    height?: number
    title?: string
  }>(),
  {
    height: 220,
  },
)

const ready = ref(false)
const missing = ref(false)
const frameSrc = computed(
  () => `${withBase('/wasm/embed.html')}?demo=${encodeURIComponent(props.name)}&height=${props.height}`,
)

onMounted(async () => {
  try {
    const response = await fetch(withBase('/wasm/vuedraw.wasm'), { method: 'HEAD' })
    ready.value = response.ok
    missing.value = !response.ok
  } catch {
    missing.value = true
  }
})
</script>

<template>
  <div class="wasm-demo" :style="{ '--demo-height': `${height}px` }">
    <div v-if="title" class="wasm-demo__label">{{ title }}</div>
    <iframe
      v-if="ready"
      class="wasm-demo__frame"
      :src="frameSrc"
      :title="title || `${name} demo`"
      loading="lazy"
      referrerpolicy="no-referrer"
    />
    <div v-else-if="missing" class="wasm-demo__fallback">
      <p><strong>Live WASM demo not built yet.</strong></p>
      <p>
        Run <code>npm run build:wasm</code> then <code>npm run docs:prepare</code>
        (or <code>npm run docs:dev</code>, which prepares assets) to embed
        <code>{{ name }}</code> from <code>web/demos/components</code>.
      </p>
    </div>
    <div v-else class="wasm-demo__fallback wasm-demo__fallback--loading">
      Checking WASM assets…
    </div>
  </div>
</template>

<style scoped>
.wasm-demo {
  margin: 1.25rem 0 1.75rem;
  border: 1px solid var(--c-border, #e5e7eb);
  border-radius: 12px;
  overflow: hidden;
  background: #f9fafb;
}

.wasm-demo__label {
  padding: 0.55rem 0.9rem;
  font-size: 0.85rem;
  color: #4b5563;
  border-bottom: 1px solid var(--c-border, #e5e7eb);
  background: #fff;
}

.wasm-demo__frame {
  display: block;
  width: 100%;
  height: var(--demo-height);
  border: 0;
  background: #f3f4f6;
}

.wasm-demo__fallback {
  padding: 1rem 1.1rem;
  font-size: 0.92rem;
  line-height: 1.5;
  color: #4b5563;
}

.wasm-demo__fallback--loading {
  color: #9ca3af;
}

.wasm-demo__fallback code {
  font-size: 0.85em;
}
</style>
