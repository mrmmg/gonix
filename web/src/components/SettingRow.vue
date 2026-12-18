<script setup lang="ts">
// A row in a settings card: title and description on the left, the control (slot) on the right.
defineProps<{ title: string; description?: string }>()
</script>

<template>
  <div class="flex items-center justify-between gap-6 border-b border-divider py-3 last:border-b-0">
    <div class="min-w-0">
      <p class="m-0 text-[14px] font-semibold text-text">{{ title }}</p>
      <p v-if="description" class="m-0 mt-0.5 text-[13px] text-muted">{{ description }}</p>
    </div>
    <div class="shrink-0"><slot /></div>
  </div>
</template>
