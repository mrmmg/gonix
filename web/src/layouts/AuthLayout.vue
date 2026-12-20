<script setup lang="ts">
import logo from "@/assets/logo.png"
import ThemeToggle from "@/components/ThemeToggle.vue"
</script>

<template>
  <main class="grid min-h-full place-items-center bg-page px-4 py-10">
    <div class="w-full max-w-[400px] rounded-modal border border-border bg-surface p-8 shadow-modal">
      <div class="mb-6 flex items-center gap-2.5">
        <img :src="logo" alt="" class="size-10" aria-hidden="true" />
        <span class="text-lg font-bold text-text">GoNix</span>
        <ThemeToggle class="ml-auto" />
      </div>
      <slot />
    </div>
  </main>
</template>
