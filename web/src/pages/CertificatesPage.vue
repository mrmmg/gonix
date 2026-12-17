<script setup lang="ts">
import { computed } from "vue"

import { api } from "@/api/client"
import Badge from "@/components/Badge.vue"
import Chips from "@/components/Chips.vue"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import Table from "@/components/Table.vue"
import { useLoad } from "@/composables/useLoad"
import { certKind, certLabel, when } from "@/lib/format"
import AppShell from "@/layouts/AppShell.vue"

const { data, loading, error, reload } = useLoad(api.certificates)
const rows = computed(() => (data.value ?? []).map((c) => ({ ...c, id: c.path })))
</script>

<template>
  <AppShell>
    <PageHeader title="Certificates" subtitle="Where each one comes from, who renews it and when it ends." />
    <PageState :loading="loading" :error="error" :empty="!rows.length" empty-text="No certificates found." @retry="reload">
      <Table :rows="rows" :columns="[{ key: 'name', label: 'Name' }, { key: 'status', label: 'Status' }, { key: 'not_after', label: 'Ends' }, { key: 'names', label: 'Names' }, { key: 'source', label: 'Source' }]">
        <template #status="{ row }"><Badge :kind="certKind(row.status)" dot>{{ certLabel(row.status) }}</Badge></template>
        <template #not_after="{ row }">{{ when(row.not_after) }}<br /><span class="text-[12px] text-muted">{{ row.remaining }}</span></template>
        <template #names="{ row }"><Chips :items="row.names" /></template>
        <template #source="{ row }">{{ row.source === "certbot" ? "Let's Encrypt (certbot)" : row.source === "gonix" ? "GoNix" : "Custom" }}</template>
      </Table>
    </PageState>
  </AppShell>
</template>
