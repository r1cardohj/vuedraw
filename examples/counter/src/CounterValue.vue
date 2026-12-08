<template>
  <Text class="count">{{ count }}</Text>
</template>

<script setup lang="ts">
defineProps<{
  count: number
}>()
</script>
