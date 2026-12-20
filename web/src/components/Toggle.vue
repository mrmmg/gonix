<script setup lang="ts">
// The 36x20 switch from the design. A real checkbox with role="switch",
// so Space toggles it and screen readers say "on / off".
defineProps<{ label: string; disabled?: boolean; hideLabel?: boolean }>()
const model = defineModel<boolean>({ default: false })
</script>

<template>
  <label class="inline-flex items-center gap-2.5" :class="disabled ? 'cursor-not-allowed opacity-50' : 'cursor-pointer'">
    <input v-model="model" type="checkbox" role="switch" class="peer sr-only" :disabled="disabled">
    <span class="relative h-5 w-9 shrink-0 rounded-full bg-border-input transition-colors peer-checked:bg-accent peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-accent
      after:absolute after:top-0.5 after:left-0.5 after:size-4 after:rounded-full after:bg-on-accent after:shadow-sm after:transition-transform after:content-[''] peer-checked:after:translate-x-4" aria-hidden="true" />
    <span :class="hideLabel ? 'sr-only' : 'text-[14px] text-text'">{{ label }}</span>
  </label>
</template>
