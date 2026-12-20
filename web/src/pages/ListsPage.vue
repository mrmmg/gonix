<script setup lang="ts">
// One page for the five small "list of named things" screens; the route says which.
import { computed } from "vue"
import { useRoute } from "vue-router"

import { ref } from "vue"

import { api } from "@/api/client"
import ActionDialog from "@/components/ActionDialog.vue"
import Badge from "@/components/Badge.vue"
import Button from "@/components/Button.vue"
import ResourceForm from "@/components/ResourceForm.vue"
import WriteButton from "@/components/WriteButton.vue"
import { resources } from "@/lib/resources"
import { useSession } from "@/stores/session"
import Callout from "@/components/Callout.vue"
import Chips from "@/components/Chips.vue"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import Table from "@/components/Table.vue"
import { useLoad } from "@/composables/useLoad"
import AppShell from "@/layouts/AppShell.vue"
import { notify } from "@/lib/notify"

interface Col { key: string; label: string }
interface Def { title: string; subtitle: string; load: () => Promise<unknown>; columns: Col[]; pick: (d: never) => Record<string, unknown>[]; note?: (d: never) => string }

const defs: Record<string, Def> = {
  "access-lists": { title: "Access Lists", subtitle: "Basic-auth users. Passwords are never shown.", load: api.accessLists,
    columns: [{ key: "name", label: "Name" }, { key: "users", label: "Users" }], pick: (d: never) => d as Record<string, unknown>[] },
  "ip-lists": { title: "IP Lists", subtitle: "Allow or block clients by address.", load: api.ipLists,
    columns: [{ key: "name", label: "Name" }, { key: "mode", label: "Mode" }, { key: "entries", label: "Addresses" }, { key: "used_by", label: "Used by" }], pick: (d: never) => d as Record<string, unknown>[] },
  "country-lists": { title: "Country Blocking", subtitle: "Allow or refuse clients by country.", load: api.countryLists,
    columns: [{ key: "name", label: "Name" }, { key: "mode", label: "Mode" }, { key: "countries", label: "Countries" }, { key: "used_by", label: "Used by" }],
    pick: (d: never) => (d as { lists?: Record<string, unknown>[] }).lists ?? [],
    note: (d: never) => ((d as { geoip_ready: boolean }).geoip_ready ? "" : "GeoIP is not set up on this server yet.") },
  "rate-limits": { title: "Rate Limits", subtitle: "How fast one client may ask.", load: api.rateLimits,
    columns: [{ key: "Name", label: "Name" }, { key: "description", label: "Limit" }, { key: "used_by", label: "Used by" }], pick: (d: never) => d as Record<string, unknown>[] },
  upstreams: { title: "Upstream Groups", subtitle: "Several backends behind one name.", load: api.upstreams,
    columns: [{ key: "name", label: "Name" }, { key: "method", label: "Method" }, { key: "servers", label: "Servers" }, { key: "used_by", label: "Used by" }], pick: (d: never) => d as Record<string, unknown>[] },
  streams: { title: "Stream Proxies", subtitle: "Forward TCP and UDP ports.", load: api.streams,
    columns: [{ key: "name", label: "Name" }, { key: "protocol", label: "Protocol" }, { key: "port", label: "Port" }, { key: "backend", label: "Backend" }, { key: "enabled", label: "State" }],
    pick: (d: never) => (d as { proxies?: Record<string, unknown>[] }).proxies ?? [],
    note: (d: never) => ((d as { ready: boolean }).ready ? "" : (d as { setup?: string }).setup || "Stream support is not active.") },
  "error-pages": { title: "Error Pages", subtitle: "Custom pages for hosts.", load: api.errorPages,
    columns: [{ key: "name", label: "Name" }, { key: "codes", label: "Codes" }, { key: "directory", label: "Folder" }], pick: (d: never) => d as Record<string, unknown>[] },
}

const route = useRoute()
// Read once: App.vue gives every route its own instance. A reactive read lets this page
// switch to the next list's definition while it still holds the previous list's data.
const listKey = String(route.meta.list)
const def = computed(() => defs[listKey])
const { data, loading, error, reload } = useLoad(() => (def.value ? def.value.load() : Promise.resolve(null)))
const rows = computed(() => (data.value && def.value ? (Array.isArray(data.value) || typeof data.value === "object" ? def.value.pick(data.value as never) : []) ?? [] : []).map((r, i) => ({ ...r, id: String(r.name ?? r.Name ?? i) })))
const note = computed(() => (data.value && def.value?.note ? def.value.note(data.value as never) : ""))
const session = useSession()
const res = computed(() => resources[listKey])

// One dialog for create, edit and delete.
const dialog = ref(false)
const mode = ref<"create" | "edit" | "delete">("create")
const target = ref("")
const form = ref<Record<string, string | number | boolean>>({})

function blank(): Record<string, string | number | boolean> {
  return Object.fromEntries(res.value.fields.map((f) => [f.key, f.default ?? (f.kind === "bool" ? false : f.kind === "number" ? 0 : "")]))
}
function openCreate() { mode.value = "create"; target.value = ""; form.value = blank(); dialog.value = true }
function openEdit(row: Record<string, unknown>) {
  mode.value = "edit"
  target.value = String(row.id)
  form.value = { ...blank(), ...(res.value.fromRow ? res.value.fromRow(row) : {}) }
  dialog.value = true
}
function openDelete(row: Record<string, unknown>) { mode.value = "delete"; target.value = String(row.id); dialog.value = true }

const method = computed(() => (mode.value === "create" ? "POST" : mode.value === "edit" ? "PUT" : "DELETE") as "POST" | "PUT" | "DELETE")
const path = computed(() => res.value.path + (mode.value === "create" ? "" : "/" + encodeURIComponent(target.value)))
const body = computed(() => (mode.value === "delete" ? undefined : res.value.body(form.value)))
async function done(message: string) { notify.ok(message); await reload() }
const asList = (v: unknown): string[] => (Array.isArray(v) ? v.map(String) : [])
</script>

<template>
  <AppShell>
    <PageHeader :title="def?.title ?? ''" :subtitle="def?.subtitle ?? ''">
      <template v-if="res" #actions><WriteButton @click="openCreate">Add {{ res.noun }}</WriteButton></template>
    </PageHeader>
    <Callout v-if="note" kind="warn" class="mb-4">{{ note }}</Callout>
    <PageState :loading="loading" :error="error" :empty="!rows.length" @retry="reload">
      <Table :rows="rows" :columns="res ? [...(def?.columns ?? []), { key: 'actions', label: '' }] : (def?.columns ?? [])">
        <template v-if="res" #actions="{ row }">
          <span class="inline-flex gap-2" :title="session.canWrite ? undefined : 'Viewers cannot change settings'">
            <Button v-if="res.fromRow" variant="secondary" size="sm" :disabled="!session.canWrite" @click="openEdit(row)">Edit</Button>
            <Button variant="danger-outline" size="sm" :disabled="!session.canWrite" @click="openDelete(row)">Delete</Button>
          </span>
        </template>
        <template v-for="c in def?.columns ?? []" :key="c.key" #[c.key]="{ row, value }">
          <Chips v-if="Array.isArray(value)" :items="asList(value)" />
          <Badge v-else-if="c.key === 'enabled'" :kind="value ? 'ok' : 'neutral'" dot>{{ value ? "Enabled" : "Disabled" }}</Badge>
          <span v-else>{{ value ?? (row as Record<string, unknown>)[c.key] }}</span>
        </template>
      </Table>
    </PageState>
    <ActionDialog v-if="res" v-model:open="dialog" :method="method" :path="path" :body="body"
      :title="mode === 'create' ? `Add ${res.noun}` : mode === 'edit' ? `Edit ${target}` : `Delete ${target}`"
      :confirm="mode === 'delete' ? `Delete the ${res.noun} ${target}? A host that still uses it blocks this.` : undefined"
      :destructive="mode === 'delete'" @done="done">
      <ResourceForm v-model="form" :fields="res.fields" :creating="mode === 'create'" />
    </ActionDialog>
  </AppShell>
</template>
