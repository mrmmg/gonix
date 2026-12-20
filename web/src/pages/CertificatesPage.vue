<script setup lang="ts">
import { computed, ref } from "vue"

import { api } from "@/api/client"
import ActionDialog from "@/components/ActionDialog.vue"
import Badge from "@/components/Badge.vue"
import Button from "@/components/Button.vue"
import Callout from "@/components/Callout.vue"
import Field from "@/components/Field.vue"
import WriteButton from "@/components/WriteButton.vue"
import { useSession } from "@/stores/session"
import Modal from "@/components/Modal.vue"
import Chips from "@/components/Chips.vue"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import Table from "@/components/Table.vue"
import { useLoad } from "@/composables/useLoad"
import { certKind, certLabel, when } from "@/lib/format"
import AppShell from "@/layouts/AppShell.vue"
import { notify } from "@/lib/notify"

const { data, loading, error, reload } = useLoad(api.certificates)
const session = useSession()
const dialog = ref(false)
const act = ref<"renew" | "wildcard" | "delete">("renew")
const target = ref("")
const info = ref<(typeof rows.value)[number] | null>(null)
const infoOpen = ref(false)
function details(row: (typeof rows.value)[number]) { info.value = row; infoOpen.value = true }
const w = ref({ domain: "", token: "", email: "", renew: false })
function renew(name: string) { act.value = "renew"; target.value = name; dialog.value = true }
function remove(name: string) { act.value = "delete"; target.value = name; dialog.value = true }
function wildcard() { act.value = "wildcard"; w.value = { domain: "", token: "", email: "", renew: false }; dialog.value = true }
const call = computed(() => {
  const n = encodeURIComponent(target.value)
  if (act.value === "renew") return { method: "POST" as const, path: `/certificates/${n}/renew`, body: { force: false }, title: `Renew ${target.value}`, preview: false, confirm: "certbot asks Let's Encrypt for a new certificate, then nginx reloads. Let's Encrypt limits how often this can be done.", label: "Renew" }
  if (act.value === "delete") return { method: "DELETE" as const, path: `/certificates/${n}`, body: undefined, title: `Delete ${target.value}`, preview: true, confirm: `Delete the certificate folder ${target.value}? A host that still uses it blocks this.`, destructive: true, label: "Delete" }
  return { method: "POST" as const, path: "/certificates/wildcard", body: { domain: w.value.domain, cloudflare_token: w.value.token, email: w.value.email, renew: w.value.renew }, title: "Wildcard certificate", preview: false, confirm: undefined, label: "Issue" }
})
async function done(m: string) { notify.ok(m); await reload() }
const rows = computed(() => (data.value ?? []).map((c) => ({ ...c, id: c.path })))
const mono = new Set(["Fingerprint (SHA-256)", "Certificate path", "Private key path"])
const infoRows = computed(() => {
  const c = info.value
  if (!c) return []
  return [
    ["Domain", c.name],
    ["Source", c.source === "certbot" ? "Let's Encrypt (certbot)" : c.source === "gonix" ? "GoNix" : "Custom"],
    ["Renewed by", c.renewed_by],
    ["Status", certLabel(c.status)],
    ["Key type", c.key_type],
    ["Valid from", when(c.not_before)],
    ["Expires", `${when(c.not_after)} (${c.remaining})`],
    ["Issuer", c.issuer],
    ["Subject", c.subject],
    ["Names", (c.names ?? []).join(", ")],
    ["Fingerprint (SHA-256)", c.fingerprint],
    ["Certificate path", c.path],
    ["Private key path", c.key_path],
    ["Key matches cert", c.key_matches ? "Yes" : "No"],
    ["Chain verification", c.chain === "ok" ? "OK" : c.chain],
  ] as [string, string][]
})
</script>

<template>
  <AppShell>
    <PageHeader title="Certificates" subtitle="Where each one comes from, who renews it and when it ends.">
      <template #actions><WriteButton @click="wildcard">Get a wildcard certificate</WriteButton></template>
    </PageHeader>
    <PageState :loading="loading" :error="error" :empty="!rows.length" empty-text="No certificates found." @retry="reload">
      <Table :rows="rows" :columns="[{ key: 'name', label: 'Name' }, { key: 'status', label: 'Status' }, { key: 'not_after', label: 'Ends' }, { key: 'names', label: 'Names' }, { key: 'source', label: 'Source' }, { key: 'actions', label: '' }]">
        <template #name="{ row }"><a href="#" class="font-semibold text-text hover:underline" @click.prevent="details(row)">{{ row.name }}</a></template>
        <template #status="{ row }"><Badge :kind="certKind(row.status)" dot>{{ certLabel(row.status) }}</Badge></template>
        <template #not_after="{ row }">{{ when(row.not_after) }}<br /><span class="text-[12px] text-muted">{{ row.remaining }}</span></template>
        <template #names="{ row }"><Chips :items="row.names" /></template>
        <template #actions="{ row }">
          <span class="inline-flex gap-2" :title="session.canWrite ? undefined : 'Viewers cannot change settings'">
            <Button variant="secondary" size="sm" @click="details(row)">Details</Button>
            <Button v-if="row.source === 'certbot'" variant="secondary" size="sm" :disabled="!session.canWrite" @click="renew(row.name)">Renew</Button>
            <Button v-if="row.source === 'gonix'" variant="danger-outline" size="sm" :disabled="!session.canWrite" @click="remove(row.name)">Delete</Button>
          </span>
        </template>
        <template #source="{ row }">{{ row.source === "certbot" ? "Let's Encrypt (certbot)" : row.source === "gonix" ? "GoNix" : "Custom" }}</template>
      </Table>
    </PageState>
    <Modal v-model:open="infoOpen" :title="info?.name ?? 'Certificate'" width="40rem">
      <dl v-if="info" class="m-0 grid grid-cols-[150px_1fr] gap-y-2 text-[13px]">
        <template v-for="[k, v] in infoRows" :key="k"><dt class="text-muted">{{ k }}</dt><dd class="m-0 break-all" :class="{ 'font-mono text-[12px]': mono.has(k) }">{{ v }}</dd></template>
      </dl>
      <Callout v-if="info?.error" kind="bad" title="Could not be read" class="mt-3">{{ info.error }}</Callout>
      <template #footer><Button variant="secondary" @click="infoOpen = false">Close</Button></template>
    </Modal>
    <ActionDialog v-model:open="dialog" :method="call.method" :path="call.path" :body="call.body" :title="call.title"
      :confirm="call.confirm" :destructive="call.destructive" :apply-label="call.label" :preview="call.preview" @done="done">
      <div v-if="act === 'wildcard'" class="flex flex-col gap-4">
        <Callout kind="info">Issues *.domain and domain with the Cloudflare DNS challenge. This can take a few minutes. The token is used once and never stored or shown.</Callout>
        <Field id="w-domain" v-model="w.domain" label="Base domain" hint="e.g. example.com" />
        <Field id="w-token" v-model="w.token" type="password" label="Cloudflare API token" autocomplete="off" hint="Needs DNS edit rights for the zone" />
        <Field id="w-email" v-model="w.email" label="Contact email (optional)" />
      </div>
    </ActionDialog>
  </AppShell>
</template>
