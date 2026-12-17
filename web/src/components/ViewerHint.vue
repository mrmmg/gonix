<script setup lang="ts">
// A write control a viewer can see but not use. The words come from the
// design: "Viewers cannot change settings".
import { useSession } from "@/stores/session"

const session = useSession()
</script>

<template>
  <span :title="session.canWrite ? undefined : 'Viewers cannot change settings'" :class="session.canWrite ? '' : 'cursor-not-allowed opacity-60'">
    <slot :disabled="!session.canWrite" />
  </span>
</template>
