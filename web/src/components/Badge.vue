<script setup lang="ts">
withDefaults(defineProps<{ kind?: "ok" | "warn" | "bad" | "info" | "neutral"; dot?: boolean }>(), { kind: "neutral" })
</script>

<template>
  <span class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-semibold"
    :class="{
      'bg-ok-bg text-ok': kind === 'ok', 'bg-warn-bg text-warn': kind === 'warn', 'bg-bad-bg text-bad': kind === 'bad',
      'bg-info-bg text-info': kind === 'info', 'bg-neutral-bg text-neutral': kind === 'neutral',
    }">
    <span v-if="dot" class="size-1.5 rounded-full bg-current" aria-hidden="true" />
    <slot />
  </span>
</template>
