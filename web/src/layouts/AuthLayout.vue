<script setup lang="ts">
import { IconLock } from "@/lib/icons"
</script>

<template>
  <main class="grid min-h-full place-items-center bg-page px-4 py-10">
    <div class="w-full max-w-[400px] rounded-modal border border-border bg-surface p-8 shadow-modal">
      <div class="mb-6 flex items-center gap-2.5">
        <span class="grid size-9 place-items-center rounded-input bg-accent text-white"><IconLock class="size-5" aria-hidden="true" /></span>
        <span class="text-lg font-bold text-text">GoNix</span>
      </div>
      <slot />
    </div>
  </main>
</template>
