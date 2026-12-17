<script setup lang="ts" generic="T extends Record<string, unknown>">
import Column from "primevue/column"
import DataTable from "primevue/datatable"

defineProps<{ rows: T[]; columns: { key: string; label: string }[]; empty?: string }>()
</script>

<template>
  <div class="overflow-hidden rounded-card border border-border bg-surface shadow-card">
    <DataTable :value="rows" data-key="id" size="large">
      <template #empty><p class="m-0 py-6 text-center text-muted">{{ empty ?? "Nothing here yet." }}</p></template>
      <Column v-for="c in columns" :key="c.key" :field="c.key" :header="c.label">
        <template #body="{ data }"><slot :name="c.key" :row="data" :value="data[c.key]">{{ data[c.key] }}</slot></template>
      </Column>
    </DataTable>
  </div>
</template>
