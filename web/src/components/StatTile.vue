<script setup lang="ts">
import Badge from "@/components/Badge.vue"
import Card from "@/components/Card.vue"

defineProps<{ label: string; value: string | number; sub?: string; kind?: "ok" | "warn" | "bad" | "info" | "neutral" }>()
</script>

<template>
  <Card>
    <p class="m-0 text-[13px] text-muted">{{ label }}</p>
    <p class="m-0 mt-1 text-[24px] font-bold text-text">{{ value }}</p>
    <Badge v-if="sub" :kind="kind" class="mt-2">{{ sub }}</Badge>
  </Card>
</template>
