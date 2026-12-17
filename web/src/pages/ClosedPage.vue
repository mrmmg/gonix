<script setup lang="ts">
import { IconClosed } from "@/lib/icons"
import AuthLayout from "@/layouts/AuthLayout.vue"
</script>

<template>
  <AuthLayout>
    <div class="flex flex-col items-center gap-3 py-4 text-center">
      <IconClosed class="size-10 text-faint" aria-hidden="true" />
      <h1 class="m-0 text-xl font-bold text-text">The panel is closed.</h1>
    </div>
  </AuthLayout>
</template>
