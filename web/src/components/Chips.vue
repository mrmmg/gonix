<script setup lang="ts">
defineProps<{ items: string[]; empty?: string }>()
</script>

<template>
  <span v-if="items.length" class="inline-flex flex-wrap gap-1.5">
    <span v-for="i in items" :key="i" class="rounded-input bg-surface-alt px-2 py-0.5 font-mono text-[12px] text-text-body">{{ i }}</span>
  </span>
  <span v-else class="text-faint">{{ empty ?? "-" }}</span>
</template>
