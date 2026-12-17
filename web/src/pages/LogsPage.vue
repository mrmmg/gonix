<script setup lang="ts">
// Pick a host, then open it on its Logs tab, where the live stream runs.
import { useRouter } from "vue-router"

import { api } from "@/api/client"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import Table from "@/components/Table.vue"
import { useLoad } from "@/composables/useLoad"
import AppShell from "@/layouts/AppShell.vue"

const router = useRouter()
const { data, loading, error, reload } = useLoad(api.hosts)
</script>

<template>
  <AppShell>
    <PageHeader title="Logs" subtitle="Choose a host to read its access log live." />
    <PageState :loading="loading" :error="error" :empty="!data?.length" @retry="reload">
      <Table :rows="(data ?? []).map((h) => ({ id: h.file, name: h.name }))" :columns="[{ key: 'name', label: 'Host' }]">
        <template #name="{ row }"><a :href="`/hosts/${row.name}`" class="font-semibold text-accent no-underline" @click.prevent="router.push(`/hosts/${row.name}`)">{{ row.name }}</a></template>
      </Table>
    </PageState>
  </AppShell>
</template>
