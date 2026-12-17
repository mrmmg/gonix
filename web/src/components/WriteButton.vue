<script setup lang="ts">
// A button that changes something. A viewer sees it disabled, with the reason.
import Button from "@/components/Button.vue"
import { useSession } from "@/stores/session"

defineProps<{ variant?: "primary" | "secondary" | "danger" | "danger-outline" | "ghost"; size?: "md" | "sm" }>()
defineEmits<{ click: [] }>()
const session = useSession()
</script>

<template>
  <span :title="session.canWrite ? undefined : 'Viewers cannot change settings'" class="inline-flex">
    <Button :variant="variant" :size="size" :disabled="!session.canWrite" @click="$emit('click')"><slot /></Button>
  </span>
</template>
