<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from "vue"
import { useRoute } from "vue-router"

import { api } from "@/api/client"
import Badge from "@/components/Badge.vue"
import Callout from "@/components/Callout.vue"
import Card from "@/components/Card.vue"
import Chips from "@/components/Chips.vue"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import ActionDialog from "@/components/ActionDialog.vue"
import Field from "@/components/Field.vue"
import Tabs from "@/components/Tabs.vue"
import WriteButton from "@/components/WriteButton.vue"
import { useRouter } from "vue-router"
import { useLoad } from "@/composables/useLoad"
import AppShell from "@/layouts/AppShell.vue"

const route = useRoute()
const router = useRouter()
const name = computed(() => String(route.params.name))
const { data: host, loading, error, reload } = useLoad(() => api.host(name.value))
const tab = ref("overview")
const config = ref("")
const lines = ref<string[]>([])
const tabs = [
  { key: "overview", label: "Overview" }, { key: "locations", label: "Locations" }, { key: "access", label: "Access" },
  { key: "config", label: "Config" }, { key: "logs", label: "Logs" },
]

let source: EventSource | undefined
function stopLive() { source?.close(); source = undefined }
onBeforeUnmount(stopLive)

// What the dialog does now. Every change is a dry run first (Review), then Apply.
type Act = "upstream" | "toggle" | "delete" | "maintenance" | "addloc" | "https" | "access"
const act = ref<Act>("upstream")
const dialog = ref(false)
const notice = ref("")
const f = ref({ upstream: "", websocket: false, path: "", cert: "", accessList: "", ipList: "", rateLimit: "", bypass: "" })
const base = computed(() => "/hosts/" + encodeURIComponent(name.value))
function start(a: Act) {
  act.value = a
  const h = host.value
  const p = h?.locations?.find((l) => l.path === "/")?.proxy
  f.value = { upstream: p?.upstream ?? "", websocket: p?.websocket ?? false, path: "", cert: "", accessList: h?.access_list ?? "", ipList: h?.ip_list ?? "", rateLimit: h?.rate_limit ?? "", bypass: "" }
  dialog.value = true
}
const call = computed<{ method: "POST" | "PUT" | "PATCH" | "DELETE"; path: string; body?: unknown; title: string; confirm?: string; destructive?: boolean; label?: string }>(() => {
  const h = host.value
  switch (act.value) {
    case "upstream": return { method: "PATCH", path: base.value, title: "Where requests go", body: { proxy: { upstream: f.value.upstream, websocket: f.value.websocket } } }
    case "access": return { method: "PATCH", path: base.value, title: "Access", body: { access_list: f.value.accessList, ip_list: f.value.ipList, rate_limit: f.value.rateLimit } }
    case "https": return { method: "PATCH", path: base.value, title: "HTTPS", body: { ssl: { certificate: f.value.cert, http2: true, http3: false, force_https: true } } }
    case "addloc": return { method: "POST", path: base.value + "/locations", title: "Add a location", body: { path: f.value.path, upstream: f.value.upstream } }
    case "maintenance": return { method: "PUT", path: base.value + "/maintenance", title: "Maintenance mode", body: { on: !h?.maintenance, bypass: f.value.bypass.split(/[\s,]+/).filter(Boolean) }, label: h?.maintenance ? "Turn off" : "Turn on" }
    case "toggle": return { method: "POST", path: base.value + (h?.enabled ? "/disable" : "/enable"), title: h?.enabled ? "Disable host" : "Enable host", confirm: h?.enabled ? "The site stops answering. Its file is kept." : "The site starts answering.", label: h?.enabled ? "Disable" : "Enable" }
    default: return { method: "DELETE", path: base.value, title: "Delete host", confirm: `Delete ${h?.name}? A backup is kept, and the site stops answering.`, destructive: true }
  }
})
async function done(m: string) {
  notice.value = m
  if (act.value === "delete") { await router.push("/hosts"); return }
  config.value = ""
  await reload()
}

watch(tab, async (t) => {
  stopLive()
  if (t === "config" && !config.value) config.value = (await api.hostConfig(name.value)).content
  if (t === "logs") {
    lines.value = (await api.hostLogs(name.value, "access")).lines
    source = new EventSource(`/api/v1/logs/stream?host=${encodeURIComponent(name.value)}`)
    source.onmessage = (e) => { lines.value = [...lines.value.slice(-499), e.data] }
    // The server ends the stream when the session ends; do not reconnect forever.
    source.addEventListener("end", stopLive)
    source.onerror = stopLive
  }
})
</script>

<template>
  <AppShell>
    <PageHeader :title="host?.name ?? name" subtitle="Every change is checked with nginx -t first and undone if nginx refuses it.">
      <template v-if="host?.managed" #actions>
        <WriteButton variant="secondary" @click="start('toggle')">{{ host.enabled ? "Disable" : "Enable" }}</WriteButton>
        <WriteButton variant="secondary" @click="start('maintenance')">Maintenance</WriteButton>
        <WriteButton variant="danger-outline" @click="start('delete')">Delete</WriteButton>
      </template>
    </PageHeader>
    <Callout v-if="notice" kind="ok" class="mb-4">{{ notice }}</Callout>
    <PageState :loading="loading" :error="error" @retry="reload">
      <Callout v-if="host && !host.managed" kind="info" title="GoNix does not manage this file">It is shown as written. Adopt it from the terminal to manage it here.</Callout>
      <Tabs v-if="host" v-model="tab" :tabs="tabs" class="mt-4">
        <template #overview>
          <Card>
            <dl class="m-0 grid grid-cols-[180px_1fr] gap-y-3 text-[14px]">
              <dt class="text-muted">State</dt><dd class="m-0"><Badge :kind="host.enabled ? 'ok' : 'neutral'" dot>{{ host.enabled ? "Enabled" : "Disabled" }}</Badge></dd>
              <dt class="text-muted">Type</dt><dd class="m-0">{{ host.mode ?? "-" }}</dd>
              <dt class="text-muted">Other names</dt><dd class="m-0"><Chips :items="host.aliases ?? []" /></dd>
              <dt class="text-muted">HTTPS</dt><dd class="m-0">{{ host.ssl ? host.ssl.certificate : "Off" }}</dd>
              <dt class="text-muted">Maintenance</dt><dd class="m-0">{{ host.maintenance ? "On" : "Off" }}</dd>
              <dt class="text-muted">Presets</dt><dd class="m-0"><Chips :items="host.presets ?? []" /></dd>
            </dl>
            <template v-if="host.managed" #footer>
              <WriteButton variant="secondary" @click="start('upstream')">Change where requests go</WriteButton>
              <WriteButton variant="secondary" @click="start('https')">Change HTTPS</WriteButton>
            </template>
          </Card>
        </template>
        <template #locations>
          <Card>
            <p v-if="!host.locations?.length" class="m-0 text-muted">No locations.</p>
            <ul v-else class="m-0 list-none space-y-3 p-0">
              <li v-for="l in host.locations" :key="l.path" class="text-[14px]">
                <span class="font-mono font-semibold">{{ l.path }}</span>
                <span class="ml-3 text-muted">{{ l.proxy ? (l.proxy.group ? "group " + l.proxy.group : l.proxy.upstream) : l.custom ? "custom block" : "" }}</span>
              </li>
            </ul>
            <template v-if="host.managed" #footer><WriteButton variant="secondary" @click="start('addloc')">Add a location</WriteButton></template>
          </Card>
        </template>
        <template #access>
          <Card>
            <dl class="m-0 grid grid-cols-[180px_1fr] gap-y-3 text-[14px]">
              <dt class="text-muted">Access list</dt><dd class="m-0">{{ host.access_list || "None" }}</dd>
              <dt class="text-muted">IP list</dt><dd class="m-0">{{ host.ip_list || "None" }}</dd>
              <dt class="text-muted">Country list</dt><dd class="m-0">{{ host.country_list || "None" }}</dd>
              <dt class="text-muted">Rate limit</dt><dd class="m-0">{{ host.rate_limit || "None" }}</dd>
            </dl>
            <template v-if="host.managed" #footer><WriteButton variant="secondary" @click="start('access')">Change access</WriteButton></template>
          </Card>
        </template>
        <template #config><pre class="m-0 overflow-auto rounded-card border border-border bg-surface p-4 font-mono text-[12px] leading-relaxed text-text-body">{{ config }}</pre></template>
        <template #logs>
          <pre class="m-0 h-[420px] overflow-auto rounded-card border border-border bg-surface p-4 font-mono text-[12px] leading-relaxed text-text-body" aria-live="off">{{ lines.join("\n") || "No log lines yet." }}</pre>
        </template>
      </Tabs>
    </PageState>
    <ActionDialog v-model:open="dialog" :method="call.method" :path="call.path" :body="call.body" :title="call.title"
      :confirm="call.confirm" :destructive="call.destructive" :apply-label="call.label" @done="done">
      <div v-if="act === 'upstream'" class="flex flex-col gap-4">
        <Field id="e-up" v-model="f.upstream" label="Send requests to" hint="e.g. http://127.0.0.1:3000" />
        <label class="flex items-center gap-2 text-[14px] text-text"><input v-model="f.websocket" type="checkbox" class="size-4" /> WebSocket support</label>
      </div>
      <div v-else-if="act === 'https'" class="flex flex-col gap-4">
        <Field id="e-cert" v-model="f.cert" label="Certificate name" hint="A folder in GoNix's certificates directory. Leave empty to turn HTTPS off." />
      </div>
      <div v-else-if="act === 'access'" class="flex flex-col gap-4">
        <Field id="e-al" v-model="f.accessList" label="Access list" hint="Empty means none" />
        <Field id="e-ip" v-model="f.ipList" label="IP list" hint="Empty means none" />
        <Field id="e-rl" v-model="f.rateLimit" label="Rate limit" hint="Empty means none" />
      </div>
      <div v-else-if="act === 'addloc'" class="flex flex-col gap-4">
        <Field id="e-path" v-model="f.path" label="Path" hint="e.g. /api/" />
        <Field id="e-lup" v-model="f.upstream" label="Send requests to" hint="e.g. http://127.0.0.1:5000" />
      </div>
      <div v-else-if="act === 'maintenance'" class="flex flex-col gap-4">
        <p class="m-0 text-[14px] text-text-body">{{ host?.maintenance ? "Visitors see the site again." : "Every visitor gets a 503 page, except the addresses below." }}</p>
        <Field v-if="!host?.maintenance" id="e-by" v-model="f.bypass" label="Addresses that still get through" hint="Optional, separated by spaces" />
      </div>
    </ActionDialog>
  </AppShell>
</template>
