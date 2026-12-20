<script setup lang="ts">
// Wizard steps: a check for done, a number for the rest, a line between.
import { IconCheck } from "@/lib/icons"

defineProps<{ steps: string[]; current: number }>()
</script>

<template>
  <ol class="m-0 flex list-none items-center gap-3 p-0" aria-label="Steps">
    <template v-for="(s, i) in steps" :key="s">
      <li class="flex items-center gap-2 text-[13px]" :aria-current="i === current ? 'step' : undefined">
        <span class="flex size-[22px] items-center justify-center rounded-full text-xs font-bold"
          :class="i <= current ? 'bg-accent text-on-accent' : 'bg-neutral-bg text-neutral'">
          <IconCheck v-if="i < current" class="size-3.5" /><template v-else>{{ i + 1 }}</template>
        </span>
        <span :class="i === current ? 'font-semibold text-text' : 'text-muted'">{{ s }}</span>
      </li>
      <li v-if="i < steps.length - 1" class="h-px w-8 bg-border" aria-hidden="true" />
    </template>
  </ol>
</template>
