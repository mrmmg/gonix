<script setup lang="ts">
// A short either/or choice (http / https, 1.0 / 1.1, Access / Error).
// Radios underneath, so the arrow keys move between the options.
defineProps<{ options: { label: string; value: string }[]; name: string; label: string; disabled?: boolean }>()
const model = defineModel<string>()
</script>

<template>
  <div role="radiogroup" :aria-label="label" class="inline-flex gap-0.5 rounded-input bg-neutral-bg p-0.5">
    <label v-for="o in options" :key="o.value" :class="disabled ? 'cursor-not-allowed opacity-50' : 'cursor-pointer'">
      <input v-model="model" type="radio" :name="name" :value="o.value" class="peer sr-only" :disabled="disabled">
      <span class="block rounded-[6px] px-3 py-1 text-[13px] font-semibold text-muted peer-checked:bg-surface peer-checked:text-text peer-checked:shadow-card peer-focus-visible:outline-2 peer-focus-visible:outline-accent">{{ o.label }}</span>
    </label>
  </div>
</template>
