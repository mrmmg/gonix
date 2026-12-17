<script setup lang="ts">
import Button from "@/components/Button.vue"
import Callout from "@/components/Callout.vue"

defineProps<{ loading: boolean; error: string; empty?: boolean; emptyText?: string }>()
defineEmits<{ retry: [] }>()
</script>

<template>
  <div v-if="loading" class="space-y-3" role="status" aria-label="Loading">
    <div v-for="n in 4" :key="n" class="h-10 animate-pulse rounded-input bg-surface-alt" />
  </div>
  <Callout v-else-if="error" kind="bad" title="Could not load this">
    {{ error }}
    <template #action><Button variant="secondary" size="sm" @click="$emit('retry')">Try again</Button></template>
  </Callout>
  <p v-else-if="empty" class="m-0 rounded-card border border-border bg-surface px-6 py-10 text-center text-muted">{{ emptyText ?? "Nothing here yet." }}</p>
  <slot v-else />
</template>
