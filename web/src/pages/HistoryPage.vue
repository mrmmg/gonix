<script setup lang="ts">
import { ref } from "vue"

import { api } from "@/api/client"
import Callout from "@/components/Callout.vue"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import Table from "@/components/Table.vue"
import { useLoad } from "@/composables/useLoad"
import { when } from "@/lib/format"
import AppShell from "@/layouts/AppShell.vue"

const { data, loading, error, reload } = useLoad(api.history)
const diff = ref<{ hash: string; text: string } | null>(null)
async function show(hash: string) {
  diff.value = { hash, text: (await api.commit(hash)).diff }
}
const lineClass = (l: string) => (l.startsWith("+") && !l.startsWith("+++") ? "text-ok" : l.startsWith("-") && !l.startsWith("---") ? "text-bad" : "text-text-body")
</script>

<template>
  <AppShell>
    <PageHeader title="History" subtitle="Every change to the nginx files, as a Git commit." />
    <PageState :loading="loading" :error="error" @retry="reload">
      <Callout v-if="data && !data.enabled" kind="info" title="History is off">Turn it on in the terminal: set history.enabled and install git.</Callout>
      <div v-else-if="data" class="grid grid-cols-[minmax(0,1fr)_minmax(0,1.3fr)] gap-6">
        <Table :rows="data.commits.map((c) => ({ ...c, id: c.hash }))" :columns="[{ key: 'time', label: 'When' }, { key: 'message', label: 'Change' }]" empty="No changes yet.">
          <template #time="{ row }">{{ when(row.time) }}</template>
          <template #message="{ row }"><a :href="'#' + row.hash" class="text-accent-dark no-underline" @click.prevent="show(row.hash)">{{ row.message }}</a></template>
        </Table>
        <pre v-if="diff" class="m-0 max-h-[70vh] overflow-auto rounded-card border border-border bg-surface p-4 font-mono text-[12px] leading-relaxed" :aria-label="'Change ' + diff.hash"><template v-for="(l, i) in diff.text.split('\n')" :key="i"><span :class="lineClass(l)">{{ l }}</span>{{ "\n" }}</template></pre>
        <p v-else class="m-0 self-start rounded-card border border-border bg-surface px-6 py-10 text-center text-muted">Pick a change to see what it did.</p>
      </div>
    </PageState>
  </AppShell>
</template>
