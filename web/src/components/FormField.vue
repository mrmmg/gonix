<script setup lang="ts">
// The frame every control sits in: label, the control (slot), then an error or a hint.
// Field, Select, Textarea and NumberField all use it, so labels look the same everywhere.
defineProps<{ label: string; id: string; hint?: string; error?: string }>()
</script>

<template>
  <div class="flex flex-col gap-1.5">
    <label :for="id" class="text-[13px] font-semibold text-text">{{ label }}</label>
    <slot />
    <p v-if="error" class="m-0 text-xs text-bad" role="alert">{{ error }}</p>
    <p v-else-if="hint" class="m-0 text-xs text-muted">{{ hint }}</p>
  </div>
</template>
