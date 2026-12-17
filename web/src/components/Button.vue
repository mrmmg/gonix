<script setup lang="ts">
import PButton from "primevue/button"
import { computed } from "vue"

const props = withDefaults(defineProps<{
  variant?: "primary" | "secondary" | "danger" | "danger-outline" | "ghost"
  size?: "md" | "sm"
  type?: "button" | "submit"
  loading?: boolean
  disabled?: boolean
}>(), { variant: "primary", size: "md", type: "button" })

const classes = computed(() => ({
  "!h-10": props.size === "md",
  "!h-8 !text-[13px]": props.size === "sm",
  "!rounded-input !font-semibold !px-4 !shadow-none": true,
  "!bg-accent !border-accent hover:!bg-accent-dark !text-white": props.variant === "primary",
  "!bg-surface !border-border-input !text-text-body hover:!bg-surface-alt": props.variant === "secondary",
  "!bg-danger !border-danger !text-white hover:!bg-danger-dark": props.variant === "danger",
  "!bg-surface !border-bad-border !text-danger-dark hover:!bg-bad-bg": props.variant === "danger-outline",
  "!bg-transparent !border-transparent !text-muted hover:!bg-neutral-bg": props.variant === "ghost",
}))
</script>

<template>
  <PButton :type="type" :loading="loading" :disabled="disabled || loading" :class="classes">
    <span class="inline-flex items-center gap-2"><slot name="icon" /><span><slot /></span></span>
  </PButton>
</template>
