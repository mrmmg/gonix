<script setup lang="ts">
import { computed, ref } from "vue"
import { useRouter } from "vue-router"

import { ApiError, api, write } from "@/api/client"
import Badge from "@/components/Badge.vue"
import WriteButton from "@/components/WriteButton.vue"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import SearchInput from "@/components/SearchInput.vue"
import Table from "@/components/Table.vue"
import Toggle from "@/components/Toggle.vue"
import { useLoad } from "@/composables/useLoad"
import AppShell from "@/layouts/AppShell.vue"
import { notify } from "@/lib/notify"
import { useSession } from "@/stores/session"

const router = useRouter()
const { data, loading, error, reload } = useLoad(api.hosts)
const session = useSession()
const q = ref("")
// Hosts whose switch was just flipped and is waiting for nginx -t. The switch is
// locked meanwhile, and shows the new state at once; on a refusal it flips back.
const busy = ref(new Set<string>())
const shown = ref(new Map<string, boolean>())
async function toggle(name: string, file: string, on: boolean) {
  busy.value = new Set(busy.value).add(file)
  shown.value = new Map(shown.value).set(file, on)
  try {
    const a = await write("POST", `/hosts/${encodeURIComponent(name)}/${on ? "enable" : "disable"}`)
    notify.ok(a.message ?? (on ? "Host enabled." : "Host disabled."))
  } catch (e) {
    notify.bad(on ? "Could not enable " + name : "Could not disable " + name, e instanceof ApiError ? e.message : undefined)
  } finally {
    await reload()
    const m = new Map(shown.value); m.delete(file); shown.value = m
    const s = new Set(busy.value); s.delete(file); busy.value = s
  }
}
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
    <SearchInput v-model="q" label="Search hosts" placeholder="Search by name" class="mb-4 w-72" />
    <PageState :loading="loading" :error="error" :empty="!rows.length" empty-text="No hosts match." @retry="reload">
      <Table :rows="rows" :columns="[{ key: 'name', label: 'Host' }, { key: 'mode', label: 'Type' }, { key: 'ssl', label: 'HTTPS' }, { key: 'enabled', label: 'State' }]">
        <template #name="{ row }">
          <a :href="`/hosts/${row.name}`" class="font-semibold text-accent-dark no-underline" @click.prevent="router.push(`/hosts/${row.name}`)">{{ row.name }}</a>
          <Badge v-if="!row.managed" kind="neutral" class="ml-2">Not managed</Badge>
          <Badge v-else-if="row.adopted" kind="info" class="ml-2">Adopted</Badge>
        </template>
        <template #ssl="{ row }"><Badge :kind="row.ssl ? 'ok' : 'neutral'">{{ row.ssl ? "HTTPS" : "HTTP" }}</Badge></template>
        <template #enabled="{ row }">
          <span v-if="!row.managed" class="text-muted">-</span>
          <span v-else :title="session.canWrite ? undefined : 'Viewers cannot change settings'" class="inline-flex">
            <Toggle :model-value="shown.get(row.id) ?? row.enabled" :label="(row.enabled ? 'Disable ' : 'Enable ') + row.name"
              hide-label :disabled="!session.canWrite || busy.has(row.id)" @update:model-value="toggle(row.name, row.id, $event)" />
          </span>
        </template>
      </Table>
    </PageState>
  </AppShell>
</template>
