<script setup lang="ts">
// Mount once (in App.vue). Toasts take our tokens, not vue-sonner's stock colours.
import { Toaster } from "vue-sonner"
import "vue-sonner/style.css"

import { theme } from "@/lib/theme"
</script>

<template>
  <Toaster position="bottom-right" close-button :duration="4000" :visible-toasts="4" :theme="theme" class="gonix-toaster" />
</template>
