<script setup lang="ts">
// One radio group: a column (or row) of choices that share a model.
defineProps<{ options: { label: string; value: string; hint?: string }[]; name: string; legend?: string; inline?: boolean; disabled?: boolean }>()
const model = defineModel<string>()
</script>

<template>
  <fieldset class="m-0 flex min-w-0 flex-col gap-2 border-0 p-0">
    <legend v-if="legend" class="mb-1.5 p-0 text-[13px] font-semibold text-text">{{ legend }}</legend>
    <div class="flex gap-x-5 gap-y-2" :class="inline ? 'flex-row flex-wrap' : 'flex-col'">
      <label v-for="o in options" :key="o.value" class="flex items-start gap-2.5 text-[14px] text-text" :class="disabled ? 'opacity-60' : 'cursor-pointer'">
        <input v-model="model" type="radio" :name="name" :value="o.value" class="check mt-px" :disabled="disabled">
        <span><span>{{ o.label }}</span><span v-if="o.hint" class="block text-xs text-muted">{{ o.hint }}</span></span>
      </label>
    </div>
  </fieldset>
</template>
