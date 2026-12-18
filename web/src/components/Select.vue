<script setup lang="ts">
// A native <select> with the shared .control look: keyboard, mobile and
// screen readers all work for free. Give it a label and it frames itself.
import FormField from "@/components/FormField.vue"

defineProps<{ options: { label: string; value: string }[]; placeholder?: string; id: string; label?: string; hint?: string; error?: string; disabled?: boolean }>()
const model = defineModel<string>()
</script>

<template>
  <component :is="label ? FormField : 'div'" v-bind="label ? { label, id, hint, error } : {}">
    <select :id="id" v-model="model" class="control" :disabled="disabled" :aria-invalid="!!error || undefined">
      <option v-if="placeholder" value="" disabled>{{ placeholder }}</option>
      <option v-for="o in options" :key="o.value" :value="o.value">{{ o.label }}</option>
    </select>
  </component>
</template>
