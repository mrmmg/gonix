<script setup lang="ts">
// The light/dark switch in the header (and on the sign-in card).
import { computed } from "vue"

import * as icons from "@/lib/icons"
import { theme, toggleTheme } from "@/lib/theme"

const label = computed(() => (theme.value === "dark" ? "Switch to light mode" : "Switch to dark mode"))
</script>

<template>
  <button type="button" :aria-label="label" :title="label" :aria-pressed="theme === 'dark'"
    class="inline-flex size-8 cursor-pointer items-center justify-center rounded-input border border-border-input bg-surface text-muted hover:bg-surface-alt hover:text-text"
    @click="toggleTheme">
    <icons.IconSun v-if="theme === 'dark'" class="size-[18px]" aria-hidden="true" />
    <icons.IconMoon v-else class="size-[18px]" aria-hidden="true" />
  </button>
</template>
