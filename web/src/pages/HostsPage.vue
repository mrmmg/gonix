<script setup lang="ts">
import { computed, ref } from "vue"
import { useRouter } from "vue-router"

import { api } from "@/api/client"
import Badge from "@/components/Badge.vue"
import WriteButton from "@/components/WriteButton.vue"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import Table from "@/components/Table.vue"
import { useLoad } from "@/composables/useLoad"
import AppShell from "@/layouts/AppShell.vue"

const router = useRouter()
const { data, loading, error, reload } = useLoad(api.hosts)
const q = ref("")
const rows = computed(() =>
  (data.value ?? [])
    .filter((h) => !q.value || h.name.includes(q.value.toLowerCase()))
    .map((h) => ({ id: h.file, name: h.name, mode: h.mode ?? (h.managed ? "-" : "hand-written"), enabled: h.enabled, ssl: !!h.ssl, managed: h.managed, adopted: !!h.adopted })),
)
</script>

<template>
  <AppShell>
    <PageHeader title="Hosts" subtitle="Every site nginx serves, managed by GoNix or not.">
      <template #actions><WriteButton @click="router.push('/hosts/new')">Add host</WriteButton></template>
    </PageHeader>
    <input v-model="q" type="search" placeholder="Search by name" aria-label="Search hosts"
      class="mb-4 h-10 w-72 rounded-input border border-border-input bg-surface px-3 text-[14px] text-text" />
    <PageState :loading="loading" :error="error" :empty="!rows.length" empty-text="No hosts match." @retry="reload">
      <Table :rows="rows" :columns="[{ key: 'name', label: 'Host' }, { key: 'mode', label: 'Type' }, { key: 'ssl', label: 'HTTPS' }, { key: 'enabled', label: 'State' }]">
        <template #name="{ row }">
          <a :href="`/hosts/${row.name}`" class="font-semibold text-accent no-underline" @click.prevent="router.push(`/hosts/${row.name}`)">{{ row.name }}</a>
          <Badge v-if="!row.managed" kind="neutral" class="ml-2">Not managed</Badge>
          <Badge v-else-if="row.adopted" kind="info" class="ml-2">Adopted</Badge>
        </template>
        <template #ssl="{ row }"><Badge :kind="row.ssl ? 'ok' : 'neutral'">{{ row.ssl ? "HTTPS" : "HTTP" }}</Badge></template>
        <template #enabled="{ row }"><Badge :kind="row.enabled ? 'ok' : 'neutral'" dot>{{ row.enabled ? "Enabled" : "Disabled" }}</Badge></template>
      </Table>
    </PageState>
  </AppShell>
</template>
