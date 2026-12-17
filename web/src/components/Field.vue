<script setup lang="ts">
import InputText from "primevue/inputtext"
import Password from "primevue/password"

defineProps<{
  label: string
  id: string
  type?: "text" | "password"
  hint?: string
  error?: string
  autocomplete?: string
  inputmode?: "text" | "numeric"
  maxlength?: number
  autofocus?: boolean
}>()
const model = defineModel<string>({ default: "" })
</script>

<template>
  <div class="flex flex-col gap-1.5">
    <label :for="id" class="text-[13px] font-semibold text-text">{{ label }}</label>
    <Password v-if="type === 'password'" v-model="model" :input-id="id" :feedback="false" toggle-mask fluid
      :autocomplete="autocomplete" :invalid="!!error" :input-props="{ autofocus }" />
    <InputText v-else :id="id" v-model="model" fluid :autocomplete="autocomplete" :inputmode="inputmode"
      :maxlength="maxlength" :invalid="!!error" :autofocus="autofocus" />
    <p v-if="error" class="m-0 text-xs text-bad" role="alert">{{ error }}</p>
    <p v-else-if="hint" class="m-0 text-xs text-muted">{{ hint }}</p>
  </div>
</template>
