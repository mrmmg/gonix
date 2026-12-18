<script setup lang="ts">
import { IconSearch } from "@/lib/icons"

defineProps<{ placeholder?: string; label: string }>()
const model = defineModel<string>({ default: "" })
</script>

<template>
  <div class="relative">
    <IconSearch class="pointer-events-none absolute top-1/2 left-3 size-[18px] -translate-y-1/2 text-faint" />
    <input v-model="model" type="search" :placeholder="placeholder" :aria-label="label" class="control pl-10">
  </div>
</template>
