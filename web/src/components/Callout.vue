<script setup lang="ts">
import { IconError, IconInfo, IconOk, IconWarn } from "@/lib/icons"

withDefaults(defineProps<{ kind?: "ok" | "warn" | "bad" | "info"; title?: string }>(), { kind: "info", title: undefined })
</script>

<template>
  <div class="flex items-start gap-3 rounded-card border px-4 py-3" role="status"
    :class="{
      'border-ok-border bg-ok-bg text-ok': kind === 'ok', 'border-warn-border bg-warn-bg text-warn': kind === 'warn',
      'border-bad-border bg-bad-bg text-bad': kind === 'bad', 'border-info-border bg-info-bg text-info': kind === 'info',
    }">
    <IconOk v-if="kind === 'ok'" class="mt-0.5 size-5 shrink-0" />
    <IconWarn v-else-if="kind === 'warn'" class="mt-0.5 size-5 shrink-0" />
    <IconError v-else-if="kind === 'bad'" class="mt-0.5 size-5 shrink-0" />
    <IconInfo v-else class="mt-0.5 size-5 shrink-0" />
    <div class="min-w-0 flex-1">
      <p v-if="title" class="m-0 font-semibold">{{ title }}</p>
      <div class="text-[13px]"><slot /></div>
    </div>
    <slot name="action" />
  </div>
</template>
