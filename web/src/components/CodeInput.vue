<script setup lang="ts">
import Field from "@/components/Field.vue"

// One field, paste friendly: spaces and dashes are dropped, 6 digits submit.
defineProps<{ label: string; id: string; error?: string; hint?: string; recovery?: boolean }>()
const model = defineModel<string>({ default: "" })
const emit = defineEmits<{ complete: [] }>()

function onUpdate(v: string) {
  model.value = v
}
function onInput() {
  const clean = model.value.replace(/[\s-]/g, "")
  if (clean !== model.value) model.value = clean
  if (!/[^0-9]/.test(clean) && clean.length === 6) emit("complete")
}
</script>

<template>
  <div @input="onInput">
    <Field :id="id" :label="label" :model-value="model" :error="error" :hint="hint" autocomplete="one-time-code"
      :inputmode="recovery ? 'text' : 'numeric'" :maxlength="recovery ? 16 : 7" autofocus @update:model-value="onUpdate" />
  </div>
</template>
