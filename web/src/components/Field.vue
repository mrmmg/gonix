<script setup lang="ts">
import { ref } from "vue"

import { IconEye, IconEyeOff } from "@/lib/icons"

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
const shown = ref(false)
</script>

<template>
  <div class="flex flex-col gap-1.5">
    <label :for="id" class="text-[13px] font-semibold text-text">{{ label }}</label>
    <div class="relative">
      <input :id="id" v-model="model" class="control" :class="{ 'pr-10': type === 'password' }"
        :type="type === 'password' && !shown ? 'password' : 'text'" :autocomplete="autocomplete" :inputmode="inputmode"
        :maxlength="maxlength" :autofocus="autofocus" :aria-invalid="!!error || undefined">
      <button v-if="type === 'password'" type="button" class="absolute inset-y-0 right-0 flex w-10 cursor-pointer items-center justify-center border-0 bg-transparent text-muted hover:text-text"
        :aria-label="shown ? 'Hide password' : 'Show password'" @click="shown = !shown">
        <IconEyeOff v-if="shown" class="size-[18px]" /><IconEye v-else class="size-[18px]" />
      </button>
    </div>
    <p v-if="error" class="m-0 text-xs text-bad" role="alert">{{ error }}</p>
    <p v-else-if="hint" class="m-0 text-xs text-muted">{{ hint }}</p>
  </div>
</template>
