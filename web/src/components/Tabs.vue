<script setup lang="ts">
import Tab from "primevue/tab"
import TabList from "primevue/tablist"
import TabPanel from "primevue/tabpanel"
import TabPanels from "primevue/tabpanels"
import PTabs from "primevue/tabs"

defineProps<{ tabs: { key: string; label: string }[] }>()
const active = defineModel<string>({ required: true })
</script>

<template>
  <PTabs v-model:value="active">
    <TabList><Tab v-for="t in tabs" :key="t.key" :value="t.key">{{ t.label }}</Tab></TabList>
    <TabPanels>
      <TabPanel v-for="t in tabs" :key="t.key" :value="t.key"><slot :name="t.key" /></TabPanel>
    </TabPanels>
  </PTabs>
</template>
