<script setup lang="ts">
import type { PlannedChange } from "@/api/schema"

defineProps<{ changes: PlannedChange[] }>()
const cls = (l: string) => (l.startsWith("+") && !l.startsWith("+++") ? "text-ok" : l.startsWith("-") && !l.startsWith("---") ? "text-bad" : "text-text-body")
const verb: Record<string, string> = { create: "Create", modify: "Change", remove: "Remove", note: "Do" }
</script>

<template>
  <div class="space-y-3">
    <p v-if="!changes.length" class="m-0 text-muted">Nothing would change.</p>
    <div v-for="(c, i) in changes" :key="i" class="overflow-hidden rounded-input border border-border">
      <p class="m-0 border-b border-border bg-surface-alt px-3 py-1.5 text-[12px] font-semibold text-text">
        {{ verb[c.action] ?? c.action }} <span class="font-mono font-normal">{{ c.path || c.note }}</span>
      </p>
      <pre v-if="c.diff" class="m-0 max-h-60 overflow-auto p-3 font-mono text-[12px] leading-relaxed"><template v-for="(l, j) in c.diff.split('\n')" :key="j"><span :class="cls(l)">{{ l }}</span>{{ "\n" }}</template></pre>
      <pre v-else-if="c.content" class="m-0 max-h-60 overflow-auto p-3 font-mono text-[12px] leading-relaxed text-ok">{{ c.content }}</pre>
    </div>
  </div>
</template>
