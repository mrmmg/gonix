<script setup lang="ts">
import Callout from "@/components/Callout.vue"
import { formatLeft, useSession } from "@/stores/session"

const session = useSession()
</script>

<template>
  <Callout v-if="session.expiring" kind="warn">Your session ends in {{ formatLeft(session.secondsLeft) }}. Unsaved changes will be lost.</Callout>
</template>
