<script setup lang="ts">
// A checkbox with its text. Pass `hint` for a second grey line.
defineProps<{ label: string; hint?: string; disabled?: boolean }>()
const model = defineModel<boolean>({ default: false })
</script>

<template>
  <label class="flex items-start gap-2.5 text-[14px] text-text" :class="disabled ? 'opacity-60' : 'cursor-pointer'">
    <input v-model="model" type="checkbox" class="check mt-px" :disabled="disabled">
    <span><span>{{ label }}</span><span v-if="hint" class="block text-xs text-muted">{{ hint }}</span></span>
  </label>
</template>
