<script setup lang="ts">
import FormField from "@/components/FormField.vue"

defineProps<{ label: string; id: string; hint?: string; error?: string; rows?: number; disabled?: boolean; mono?: boolean }>()
const model = defineModel<string>({ default: "" })
</script>

<template>
  <FormField :label="label" :id="id" :hint="hint" :error="error">
    <textarea :id="id" v-model="model" :rows="rows ?? 5" class="control" :class="{ '!font-sans !text-[14px]': mono === false }" :disabled="disabled" :aria-invalid="!!error || undefined" />
  </FormField>
</template>
