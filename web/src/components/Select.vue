<script setup lang="ts">
import PSelect from "primevue/select"

defineProps<{ options: { label: string; value: string }[]; placeholder?: string; id?: string }>()
const model = defineModel<string>()
</script>

<template>
  <PSelect v-model="model" :options="options" option-label="label" option-value="value" :placeholder="placeholder" :input-id="id" fluid />
</template>
