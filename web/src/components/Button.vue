<script setup lang="ts">
import { computed } from "vue"

const props = withDefaults(defineProps<{
  variant?: "primary" | "secondary" | "danger" | "danger-outline" | "ghost"
  size?: "md" | "sm"
  type?: "button" | "submit"
  loading?: boolean
  disabled?: boolean
}>(), { variant: "primary", size: "md", type: "button" })

const classes = computed(() => [
  "inline-flex cursor-pointer items-center justify-center gap-2 whitespace-nowrap rounded-input border font-semibold",
  "disabled:cursor-not-allowed disabled:opacity-50",
  props.size === "md" ? "h-10 px-4 text-[14px]" : "h-8 px-3 text-[13px]",
  {
    primary: "border-accent bg-accent text-on-accent hover:bg-accent-hover",
    secondary: "border-border-input bg-surface text-text-body hover:bg-surface-alt",
    danger: "border-danger bg-danger text-on-accent hover:brightness-90",
    "danger-outline": "border-bad-border bg-surface text-danger-dark hover:bg-bad-bg",
    ghost: "border-transparent bg-transparent text-muted hover:bg-neutral-bg",
  }[props.variant],
])
</script>

<template>
  <button :type="type" :disabled="disabled || loading" :aria-busy="loading || undefined" :class="classes">
    <span v-if="loading" class="size-4 animate-spin rounded-full border-2 border-current border-t-transparent" aria-hidden="true" />
    <slot v-else name="icon" />
    <span><slot /></span>
  </button>
</template>
