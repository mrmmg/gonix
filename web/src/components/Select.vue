<script setup lang="ts">
// A native <select> with the shared .control look: keyboard, mobile and
// screen readers all work for free.
defineProps<{ options: { label: string; value: string }[]; placeholder?: string; id?: string }>()
const model = defineModel<string>()
</script>

<template>
  <select :id="id" v-model="model" class="control">
    <option v-if="placeholder" value="" disabled>{{ placeholder }}</option>
    <option v-for="o in options" :key="o.value" :value="o.value">{{ o.label }}</option>
  </select>
</template>
