<script setup lang="ts">
import Dialog from "primevue/dialog"

defineProps<{ title: string; width?: string }>()
const open = defineModel<boolean>("open", { default: false })
</script>

<template>
  <Dialog v-model:visible="open" modal :header="title" :style="{ width: width ?? '30rem' }" :draggable="false" dismissable-mask>
    <slot />
    <template #footer><slot name="footer" /></template>
  </Dialog>
</template>
