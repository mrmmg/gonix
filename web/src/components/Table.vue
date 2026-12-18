<script setup lang="ts" generic="T extends Record<string, unknown>">
defineProps<{ rows: T[]; columns: { key: string; label: string }[]; empty?: string }>()
</script>

<template>
  <div class="overflow-x-auto rounded-card border border-border bg-surface shadow-card">
    <table class="w-full border-collapse text-left text-[14px]">
      <thead>
        <tr class="bg-surface-alt">
          <th v-for="c in columns" :key="c.key" scope="col" class="h-10 border-b border-border px-5 text-[11px] font-semibold uppercase tracking-wide text-muted">{{ c.label }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-if="!rows.length"><td :colspan="columns.length" class="py-6 text-center text-muted">{{ empty ?? "Nothing here yet." }}</td></tr>
        <tr v-for="(row, i) in rows" :key="String(row.id ?? i)" class="border-b border-divider last:border-b-0">
          <td v-for="c in columns" :key="c.key" class="h-[60px] px-5 text-text">
            <slot :name="c.key" :row="row" :value="row[c.key]">{{ row[c.key] }}</slot>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
