<script setup lang="ts">
import { computed } from "vue"

import { IconClock } from "@/lib/icons"
import { formatLeft, useSession } from "@/stores/session"

const session = useSession()
const label = computed(() => formatLeft(session.secondsLeft))
</script>

<template>
  <span class="inline-flex items-center gap-1.5 text-[13px] tabular-nums" :class="session.expiring ? 'font-semibold text-warn' : 'text-muted'"
    :aria-label="'Session ends in ' + label">
    <IconClock class="size-4" aria-hidden="true" />
    <span>session {{ label }}</span>
  </span>
</template>
