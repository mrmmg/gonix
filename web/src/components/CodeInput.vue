<script setup lang="ts">
import Field from "@/components/Field.vue"
import OtpInput from "@/components/OtpInput.vue"

// Authenticator code: six boxes, paste friendly, submits on the sixth digit.
// Recovery code: one text field (spaces and dashes are dropped).
defineProps<{ label: string; id: string; error?: string; hint?: string; recovery?: boolean }>()
const model = defineModel<string>({ default: "" })
defineEmits<{ complete: [] }>()
</script>

<template>
  <Field v-if="recovery" :id="id" v-model="model" :label="label" :error="error" :hint="hint" autocomplete="one-time-code"
    :maxlength="16" autofocus @update:model-value="model = $event.replace(/[\s-]/g, '')" />
  <OtpInput v-else :id="id" v-model="model" :label="label" :error="error" @complete="$emit('complete')" />
</template>
