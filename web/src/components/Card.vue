<script setup lang="ts">
defineProps<{ title?: string }>()
</script>

<template>
  <section class="rounded-card border border-border bg-surface p-6 shadow-card">
    <header v-if="title || $slots.actions" class="mb-4 flex items-center justify-between gap-3">
      <h2 class="m-0 text-base font-semibold text-text">{{ title }}</h2>
      <slot name="actions" />
    </header>
    <slot />
    <footer v-if="$slots.footer" class="mt-5 flex justify-end gap-2"><slot name="footer" /></footer>
  </section>
</template>
