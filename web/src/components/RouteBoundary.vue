<script setup lang="ts">
// A screen that throws while it draws must not leave the previous screen on
// show under a new URL. This catches the error, says so, and clears itself
// on the next move. The error is swallowed here, so it is not in the console.
import { onErrorCaptured, ref, watch } from "vue"
import { useRoute } from "vue-router"

import Button from "@/components/Button.vue"
import Callout from "@/components/Callout.vue"

const route = useRoute()
const failed = ref(false)
watch(() => route.fullPath, () => { failed.value = false })
onErrorCaptured(() => {
  failed.value = true
  return false
})
</script>

<template>
  <main v-if="failed" class="mx-auto max-w-xl px-6 py-16">
    <Callout kind="bad" title="This page could not be shown">
      Something went wrong while drawing it. Your data is safe. Try again, or pick another page from the menu.
      <template #action><Button variant="secondary" size="sm" @click="failed = false">Try again</Button></template>
    </Callout>
  </main>
  <slot v-else />
</template>
