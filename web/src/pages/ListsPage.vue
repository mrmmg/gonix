<script setup lang="ts">
// One page for the five small "list of named things" screens; the route says which.
import { computed } from "vue"
import { useRoute } from "vue-router"

import { api } from "@/api/client"
import Badge from "@/components/Badge.vue"
import Callout from "@/components/Callout.vue"
import Chips from "@/components/Chips.vue"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import Table from "@/components/Table.vue"
import { useLoad } from "@/composables/useLoad"
import AppShell from "@/layouts/AppShell.vue"

interface Col { key: string; label: string }
interface Def { title: string; subtitle: string; load: () => Promise<unknown>; columns: Col[]; pick: (d: never) => Record<string, unknown>[]; note?: (d: never) => string }

const defs: Record<string, Def> = {
  "access-lists": { title: "Access Lists", subtitle: "Basic-auth users. Passwords are never shown.", load: api.accessLists,
    columns: [{ key: "name", label: "Name" }, { key: "users", label: "Users" }], pick: (d: never) => d as Record<string, unknown>[] },
  "ip-lists": { title: "IP Lists", subtitle: "Allow or block clients by address.", load: api.ipLists,
    columns: [{ key: "name", label: "Name" }, { key: "mode", label: "Mode" }, { key: "entries", label: "Addresses" }, { key: "used_by", label: "Used by" }], pick: (d: never) => d as Record<string, unknown>[] },
  "country-lists": { title: "Country Blocking", subtitle: "Allow or refuse clients by country.", load: api.countryLists,
    columns: [{ key: "name", label: "Name" }, { key: "mode", label: "Mode" }, { key: "countries", label: "Countries" }, { key: "used_by", label: "Used by" }],
    pick: (d: never) => (d as { lists: Record<string, unknown>[] }).lists,
    note: (d: never) => ((d as { geoip_ready: boolean }).geoip_ready ? "" : "GeoIP is not set up on this server yet.") },
  "rate-limits": { title: "Rate Limits", subtitle: "How fast one client may ask.", load: api.rateLimits,
    columns: [{ key: "Name", label: "Name" }, { key: "description", label: "Limit" }, { key: "used_by", label: "Used by" }], pick: (d: never) => d as Record<string, unknown>[] },
  upstreams: { title: "Upstream Groups", subtitle: "Several backends behind one name.", load: api.upstreams,
    columns: [{ key: "name", label: "Name" }, { key: "method", label: "Method" }, { key: "servers", label: "Servers" }, { key: "used_by", label: "Used by" }], pick: (d: never) => d as Record<string, unknown>[] },
  streams: { title: "Stream Proxies", subtitle: "Forward TCP and UDP ports.", load: api.streams,
    columns: [{ key: "name", label: "Name" }, { key: "protocol", label: "Protocol" }, { key: "port", label: "Port" }, { key: "backend", label: "Backend" }, { key: "enabled", label: "State" }],
    pick: (d: never) => (d as { proxies: Record<string, unknown>[] }).proxies,
    note: (d: never) => ((d as { ready: boolean }).ready ? "" : (d as { setup?: string }).setup || "Stream support is not active.") },
  "error-pages": { title: "Error Pages", subtitle: "Custom pages for hosts.", load: api.errorPages,
    columns: [{ key: "name", label: "Name" }, { key: "codes", label: "Codes" }, { key: "directory", label: "Folder" }], pick: (d: never) => d as Record<string, unknown>[] },
}

const route = useRoute()
const def = computed(() => defs[String(route.meta.list)])
const { data, loading, error, reload } = useLoad(() => def.value.load())
const rows = computed(() => (data.value ? def.value.pick(data.value as never) : []).map((r, i) => ({ ...r, id: String(r.name ?? r.Name ?? i) })))
const note = computed(() => (data.value && def.value.note ? def.value.note(data.value as never) : ""))
const asList = (v: unknown): string[] => (Array.isArray(v) ? v.map(String) : [])
</script>

<template>
  <AppShell>
    <PageHeader :title="def.title" :subtitle="def.subtitle" />
    <Callout v-if="note" kind="warn" class="mb-4">{{ note }}</Callout>
    <PageState :loading="loading" :error="error" :empty="!rows.length" @retry="reload">
      <Table :rows="rows" :columns="def.columns">
        <template v-for="c in def.columns" :key="c.key" #[c.key]="{ row, value }">
          <Chips v-if="Array.isArray(value)" :items="asList(value)" />
          <Badge v-else-if="c.key === 'enabled'" :kind="value ? 'ok' : 'neutral'" dot>{{ value ? "Enabled" : "Disabled" }}</Badge>
          <span v-else>{{ value ?? row[c.key] }}</span>
        </template>
      </Table>
    </PageState>
  </AppShell>
</template>
