<script setup lang="ts">
import { api } from "@/api/client"
import Badge from "@/components/Badge.vue"
import Button from "@/components/Button.vue"
import Callout from "@/components/Callout.vue"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import Table from "@/components/Table.vue"
import { useLoad } from "@/composables/useLoad"
import AppShell from "@/layouts/AppShell.vue"

const { data, loading, error, reload } = useLoad(api.check)
const kind = (s: string) => (s === "error" ? "bad" : s === "warn" ? "warn" : "info")
</script>

<template>
  <AppShell>
    <PageHeader title="Config Check" subtitle="Conflicts, missing files, certificates that end soon and backends that do not answer.">
      <template #actions><Button variant="secondary" :loading="loading" @click="reload">Run again</Button></template>
    </PageHeader>
    <PageState :loading="loading" :error="error" @retry="reload">
      <template v-if="data">
        <Callout :kind="data.nginx_ok ? 'ok' : 'bad'" :title="data.nginx_ok ? 'nginx -t passes' : 'nginx -t fails'" class="mb-4">
          <pre class="m-0 whitespace-pre-wrap font-mono text-[12px]">{{ data.nginx_test }}</pre>
        </Callout>
        <p v-if="!data.findings.length" class="m-0 rounded-card border border-border bg-surface px-6 py-10 text-center text-muted">No problems found.</p>
        <Table v-else :rows="data.findings.map((f, i) => ({ ...f, id: String(i) }))" :columns="[{ key: 'severity', label: 'Level' }, { key: 'target', label: 'About' }, { key: 'message', label: 'What' }]">
          <template #severity="{ row }"><Badge :kind="kind(row.severity)">{{ row.severity }}</Badge></template>
        </Table>
      </template>
    </PageState>
  </AppShell>
</template>
